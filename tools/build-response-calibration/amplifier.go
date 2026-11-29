package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	toneCenter      = 50
	toneDirectory   = "tone-controls-by-gain-and-solo"
	toneResponse    = toneDirectory + "/tone-response.csv"
	toneValidation  = "tone-preview-validation/measured-and-predicted.csv"
	toneCorrections = "tone-interaction-corrections/calibration-corrections.csv"
	minAmpAnchors   = 198
)

var gainModes = []string{"LOW", "MIDDLE", "HIGH"}
var toneKnobs = []string{"Bass", "Middle", "Treble"}

type ampAnchor struct {
	Level      *int               `json:"level,omitempty"`
	Base       []int16            `json:"base,omitempty"`
	Tone       map[string][]int16 `json:"tone"`
	Correction map[string][]int16 `json:"correction"`
}

type ampCalibration struct {
	models      []string
	frequencies []float64
	indexes     map[float64]int
	anchors     map[string]*ampAnchor
}

func (m measurements) amplifiers() (ampCalibration, error) {
	path := filepath.Join(string(m), toneDirectory, "manifest.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return ampCalibration{}, err
	}
	var manifest struct{ Models []string }
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return ampCalibration{}, fmt.Errorf("%s: %w", path, err)
	}
	grid, err := m.ampGrid()
	if err != nil {
		return ampCalibration{}, err
	}
	a := ampCalibration{
		models: manifest.Models, frequencies: grid,
		indexes: make(map[float64]int, len(grid)), anchors: make(map[string]*ampAnchor),
	}
	for index, hz := range grid {
		a.indexes[hz] = index
	}
	for _, collect := range []func(measurements) error{a.readTones, a.readToneAdjustments, a.readToneCorrections, a.readBaseline} {
		if err := collect(m); err != nil {
			return ampCalibration{}, err
		}
	}
	if len(a.anchors) < minAmpAnchors {
		return ampCalibration{}, fmt.Errorf("got %d amp anchors, want at least %d", len(a.anchors), minAmpAnchors)
	}
	return a, nil
}

func (m measurements) ampGrid() ([]float64, error) {
	grid := make(map[float64]struct{})
	if err := m.rows(frequencyResponse, func(r *csvRow) {
		grid[r.number(frequencyColumn)] = struct{}{}
	}); err != nil {
		return nil, err
	}
	if len(grid) == 0 {
		return nil, fmt.Errorf("%s: empty amp frequency grid", frequencyResponse)
	}
	return slices.Sorted(maps.Keys(grid)), nil
}

func (a ampCalibration) anchor(r *csvRow, state captureState) *ampAnchor {
	solo := 0
	if state.solo == "True" {
		solo = 1
	}
	key := fmt.Sprintf("%d/%d/%d/%s", r.choice(state.model, a.models), r.choice(state.mode, gainModes), solo, state.gain)
	anchor := a.anchors[key]
	if anchor == nil {
		anchor = &ampAnchor{Tone: make(map[string][]int16), Correction: make(map[string][]int16)}
		a.anchors[key] = anchor
	}
	return anchor
}

func (a ampCalibration) toneAnchor(r *csvRow) *ampAnchor {
	return a.anchor(r, captureState{
		model: r.text("amp"), mode: r.text("mode"), solo: r.text("solo"), gain: r.text("gain"),
	})
}

func (a ampCalibration) index(r *csvRow) int {
	hz := r.number(frequencyColumn)
	index, ok := a.indexes[hz]
	if !ok {
		r.fail(fmt.Errorf("frequency %g Hz is outside the amp frequency grid", hz))
	}
	return index
}

func (a ampCalibration) setPoint(values []int16, index int, value int16) []int16 {
	if values == nil {
		values = make([]int16, len(a.frequencies))
		for i := range values {
			values[i] = missing
		}
	}
	values[index] = value
	return values
}

func (a ampCalibration) readTones(m measurements) error {
	thru := make(map[int]float64, len(a.frequencies))
	if err := m.rows(toneResponse, func(r *csvRow) {
		if r.text("amp") == thruModel && r.text("control") == "Bass" && r.text("value") == "0" {
			thru[a.index(r)] = r.number("midpoint_left_dbfs")
		}
	}); err != nil {
		return err
	}
	if len(thru) != len(a.frequencies) {
		return fmt.Errorf("%s: THRU reference does not cover the amp frequency grid", toneResponse)
	}
	return m.rows(toneResponse, func(r *csvRow) {
		if r.text("amp") == thruModel {
			return
		}
		anchor, index := a.toneAnchor(r), a.index(r)
		level := r.integer("amp_level")
		anchor.Level = &level
		delta := int16(missing)
		if r.text("usable_left") == "1" {
			if r.text("midpoint_left_dbfs") != "" {
				db := r.number("midpoint_left_dbfs") - thru[index]
				anchor.Base = a.setPoint(anchor.Base, index, pack(db))
			}
			delta = r.packed("delta_left_db")
		}
		key := fmt.Sprintf("%d/%s", r.choice(r.text("control"), toneKnobs), r.text("value"))
		anchor.Tone[key] = a.setPoint(anchor.Tone[key], index, delta)
	})
}

func (a ampCalibration) readToneAdjustments(m measurements) error {
	return m.rows(toneValidation, func(r *csvRow) {
		if r.text("test") != "interpolation" || r.text("channel") != "L" || r.text("amp") == thruModel {
			return
		}
		var key string
		for i, knob := range toneKnobs {
			position := r.integer(strings.ToLower(knob))
			if position == toneCenter {
				continue
			}
			if key != "" {
				r.fail(fmt.Errorf("expected one non-centred tone control"))
				return
			}
			key = fmt.Sprintf("%d/%d", i, position)
		}
		if key == "" {
			r.fail(fmt.Errorf("expected one non-centred tone control"))
			return
		}
		anchor := a.toneAnchor(r)
		value := int16(missing)
		if r.text("usable") == "1" {
			value = r.packed("measured_delta_db")
		}
		anchor.Tone[key] = a.setPoint(anchor.Tone[key], a.index(r), value)
	})
}

func (a ampCalibration) readToneCorrections(m measurements) error {
	return m.rows(toneCorrections, func(r *csvRow) {
		anchor := a.toneAnchor(r)
		corner := strings.Join([]string{r.text("bass"), r.text("middle"), r.text("treble")}, "/")
		anchor.Correction[corner] = a.setPoint(anchor.Correction[corner], a.index(r), r.packed("correction_left_db"))
	})
}

func (a ampCalibration) readBaseline(m measurements) error {
	clipped, err := m.clipped("")
	if err != nil {
		return err
	}
	return m.rows(frequencyResponse, func(r *csvRow) {
		gain := r.text("gain")
		if r.text("test") != "grid" || (gain != "0" && gain != "90") || !r.qualified(clipped) {
			return
		}
		anchor := a.anchor(r, r.state())
		level := r.integer("level")
		anchor.Level = &level
		anchor.Base = a.setPoint(anchor.Base, a.index(r), r.packed("left_vs_sent_stimulus_db"))
	})
}
