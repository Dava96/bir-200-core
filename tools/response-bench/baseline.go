package main

import (
	"errors"
	"path/filepath"

	"github.com/Dava96/bir-200-core/amp"
)

type baselineCapture struct {
	setting
	test string
}

func (b bench) baseline() error {
	if err := b.baselinePass("", false); err != nil {
		return err
	}
	return b.baselinePass(middleDirectory, true)
}

func (b bench) baselinePass(directory string, middleOnly bool) (err error) {
	fields := []string{"test", "model", "gain", "gain_switch", "level", "solo", "solo_level"}
	summary := b.csv(filepath.Join(directory, "capture-summary.csv"), append(fields, "peak_full_scale")...)
	curves := b.csv(filepath.Join(directory, "frequency-response.csv"),
		append(fields, "frequency_hz", "output_left_dbfs", "left_vs_sent_stimulus_db", "valid_left")...)
	defer func() { err = errors.Join(err, summary.close(), curves.close()) }()
	if err := errors.Join(summary.err, curves.err); err != nil {
		return err
	}
	for model := amp.Thru; model <= amp.ConcertBass; model++ {
		for _, capture := range baselinePlan(model, middleOnly) {
			channel, err := b.representative(capture.setting)
			if err != nil {
				return err
			}
			labels := append([]string{capture.test}, capture.labels()...)
			labels = append(labels, integer(capture.soloLevel))
			summary.write(append(labels, number(channel.Peak)))
			for _, point := range channel.Points {
				curves.write(append(labels, number(point.Hz), number(point.Reading.LevelDBFS),
					number(point.GainDB), valid(point.Reading.Flags == 0 && !channel.Clipped)))
			}
			if err := errors.Join(summary.err, curves.err); err != nil {
				return err
			}
		}
	}
	return nil
}

func baselinePlan(model amp.Model, middleOnly bool) []baselineCapture {
	start := setting{model: model, gain: midGain, mode: amp.GainMiddle, tone: neutralTone, level: center, soloLevel: center}
	if middleOnly {
		startSolo := start
		startSolo.solo = true
		return append([]baselineCapture{{start, "grid"}, {startSolo, "solo"}}, levelSweeps(start)...)
	}
	var plan []baselineCapture
	for _, gain := range []int{minControl, lowGain, midGain, gridUpperGain, highGain} {
		for mode := amp.GainLow; mode <= amp.GainHigh; mode++ {
			start.gain, start.mode, start.solo = gain, mode, false
			plan = append(plan, baselineCapture{start, "grid"})
			if gain == lowGain || gain == highGain {
				start.solo = true
				plan = append(plan, baselineCapture{start, "solo"})
			}
		}
	}
	for _, profile := range []struct {
		gain int
		mode amp.GainSetting
	}{{lowGain, amp.GainLow}, {highGain, amp.GainHigh}} {
		start.gain, start.mode = profile.gain, profile.mode
		plan = append(plan, levelSweeps(start)...)
	}
	return plan
}

func levelSweeps(start setting) []baselineCapture {
	var plan []baselineCapture
	for _, level := range []int{minControl, quarter, threeQuarters, maxControl} {
		volume, solo := start, start
		volume.level, volume.solo = level, false
		solo.soloLevel, solo.solo = level, true
		plan = append(plan, baselineCapture{volume, "level"}, baselineCapture{solo, "solo-level"})
	}
	return plan
}
