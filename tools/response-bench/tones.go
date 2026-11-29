package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/response"
)

const (
	firstHeadroomLevel = 35
	lastHeadroomLevel  = 15
)

type toneCaptures map[toneSettings]response.Channel

var toneCorners = []int{minControl, maxControl}

func (b bench) tones() (err error) {
	fields := []string{"amp", "gain", "mode", "amp_level", "solo"}
	endpoints := b.csv(filepath.Join(toneDirectory, "tone-response.csv"),
		append(fields, "control", "value", "frequency_hz", "midpoint_left_dbfs", "delta_left_db", "usable_left")...)
	preview := b.csv(filepath.Join(previewDirectory, "measured-and-predicted.csv"),
		append(fields, "test", "channel", "bass", "middle", "treble", "frequency_hz", "measured_delta_db", "usable")...)
	corrections := b.csv(filepath.Join(correctionDirectory, "calibration-corrections.csv"),
		append(fields, "bass", "middle", "treble", "frequency_hz", "correction_left_db")...)
	defer func() { err = errors.Join(err, endpoints.close(), preview.close(), corrections.close()) }()
	if err := errors.Join(endpoints.err, preview.err, corrections.err); err != nil {
		return err
	}
	start := setting{model: amp.Thru, gain: lowGain, mode: amp.GainLow, tone: neutralTone, level: center, soloLevel: center}
	thru, err := b.representative(start)
	if err != nil {
		return err
	}
	for _, point := range thru.Points {
		endpoints.write(append(start.labels(), "Bass", "0", number(point.Hz),
			number(point.Reading.LevelDBFS), "", valid(point.Reading.Flags == 0)))
	}
	for model := amp.Natural; model <= amp.ConcertBass; model++ {
		fmt.Fprintln(os.Stderr, "Measuring tone controls for", models[model])
		for _, gain := range []int{lowGain, midGain, highGain} {
			for mode := amp.GainLow; mode <= amp.GainHigh; mode++ {
				for _, solo := range []bool{false, true} {
					s := setting{model: model, gain: gain, mode: mode, tone: neutralTone, soloLevel: center, solo: solo}
					extra := extendedToneProfile(s)
					states := tonePlan(extra)
					level, captures, err := b.measureTones(s, states)
					if err != nil {
						return err
					}
					s.level = level
					captures.write(s, states, endpoints, preview, corrections)
					if err := errors.Join(endpoints.err, preview.err, corrections.err); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func extendedToneProfile(s setting) bool {
	return (s.gain == lowGain && s.mode == amp.GainLow && !s.solo) ||
		(s.gain == midGain && s.mode == amp.GainMiddle) ||
		(s.gain == highGain && s.mode == amp.GainHigh && s.solo)
}

func tonePlan(extended bool) []toneSettings {
	states := []toneSettings{neutralTone}
	for control := range neutralTone {
		for _, value := range toneCorners {
			tone := neutralTone
			tone[control] = value
			states = append(states, tone)
		}
		if extended {
			for _, value := range []int{quarter, threeQuarters} {
				tone := neutralTone
				tone[control] = value
				states = append(states, tone)
			}
		}
	}
	if extended {
		for a := range neutralTone {
			for b := a + 1; b < len(neutralTone); b++ {
				for _, x := range toneCorners {
					for _, y := range toneCorners {
						tone := neutralTone
						tone[a], tone[b] = x, y
						states = append(states, tone)
					}
				}
			}
		}
		for _, x := range toneCorners {
			for _, y := range toneCorners {
				for _, z := range toneCorners {
					states = append(states, toneSettings{x, y, z})
				}
			}
		}
	}
	return states
}

func (b bench) measureTones(s setting, states []toneSettings) (int, toneCaptures, error) {
	for _, level := range []int{center, firstHeadroomLevel, quarter, lastHeadroomLevel} {
		captures := make(toneCaptures, len(states))
		s.level = level
		for _, tone := range states {
			s.tone = tone
			channel, err := b.representative(s)
			if err != nil {
				return 0, nil, err
			}
			if channel.Clipped || channel.Peak >= maxPeak {
				break
			}
			captures[tone] = channel
		}
		if len(captures) == len(states) {
			return level, captures, nil
		}
	}
	return 0, nil, fmt.Errorf("headroom exhausted for %s/%s gain %d (Solo %t)", models[s.model], modes[s.mode], s.gain, s.solo)
}

func (captures toneCaptures) write(s setting, states []toneSettings, endpoints, preview, corrections *table) {
	labels := s.labels()
	midpoint := captures[neutralTone]
	for _, tone := range states {
		changed := tone.changed()
		if len(changed) == 0 {
			continue
		}
		control := changed[0]
		for i, point := range captures[tone].Points {
			hz := number(point.Hz)
			value, usable := delta(point, midpoint.Points[i])
			switch {
			case len(changed) > 1:
				residual, ok := captures.residual(tone, changed, i)
				corrections.write(append(labels, integer(tone[0]), integer(tone[1]), integer(tone[2]), hz, optional(residual, ok)))
			case tone[control] == quarter || tone[control] == threeQuarters:
				preview.write(append(labels, "interpolation", "L", integer(tone[0]), integer(tone[1]), integer(tone[2]), hz, optional(value, usable), valid(usable)))
			default:
				endpoints.write(append(labels, toneLabels[control], integer(tone[control]), hz,
					number(midpoint.Points[i].Reading.LevelDBFS), optional(value, usable), valid(usable)))
			}
		}
	}
}

func (t toneSettings) changed() []int {
	var controls []int
	for i, value := range t {
		if value != center {
			controls = append(controls, i)
		}
	}
	return controls
}

func (captures toneCaptures) residual(tone toneSettings, controls []int, index int) (float64, bool) {
	ref := captures[neutralTone].Points[index]
	value, usable := delta(captures[tone].Points[index], ref)
	for _, control := range controls {
		single := neutralTone
		single[control] = tone[control]
		part, ok := delta(captures[single].Points[index], ref)
		value, usable = value-part, usable && ok
	}
	if len(controls) == len(neutralTone) {
		for _, control := range controls {
			pair := tone
			pair[control] = center
			part, ok := captures.residual(pair, pair.changed(), index)
			value, usable = value-part, usable && ok
		}
	}
	return value, usable
}

func delta(point, reference response.Point) (float64, bool) {
	return point.Reading.LevelDBFS - reference.Reading.LevelDBFS, point.Reading.Flags == 0 && reference.Reading.Flags == 0
}

func optional(value float64, usable bool) string {
	if !usable {
		return ""
	}
	return number(value)
}
