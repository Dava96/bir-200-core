package main

import (
	"fmt"
	"path/filepath"
	"slices"
)

const (
	medianDivisor     = 2
	minLevelFrequency = 100
	maxLevelFrequency = 4000
)

type volumeSweep struct {
	control, parameter, sweep, reference string
}

type referenceBin struct {
	state captureState
	hz    float64
}

func (m measurements) volumeOffsets(models []string) (map[string]int16, error) {
	differences := make(map[string][]float64)
	for _, directory := range []string{"", "gain-60-middle"} {
		clipped, err := m.clipped(directory)
		if err != nil {
			return nil, err
		}
		for _, sweep := range []volumeSweep{
			{"level", "amp", "level", "grid"},
			{"solo_level", "solo", "solo-level", "solo"},
		} {
			if err := m.readVolumeSweep(directory, sweep, clipped, models, differences); err != nil {
				return nil, err
			}
		}
	}
	offsets := make(map[string]int16, len(differences))
	for key, samples := range differences {
		slices.Sort(samples)
		low, high := samples[(len(samples)-1)/medianDivisor], samples[len(samples)/medianDivisor]
		offsets[key] = pack((low + high) / medianDivisor)
	}
	return offsets, nil
}

func (m measurements) readVolumeSweep(directory string, sweep volumeSweep, clipped map[captureState]bool, models []string, differences map[string][]float64) error {
	windows := make(map[referenceBin]map[string]float64)
	if err := m.rows(filepath.Join(directory, frequencyResponse), func(r *csvRow) {
		test, position := r.text("test"), r.text(sweep.control)
		if (test != sweep.sweep && test != sweep.reference) || !r.qualified(clipped) ||
			(test == sweep.reference) != (position == referenceLevel) {
			return
		}
		hz := r.number(frequencyColumn)
		if hz < minLevelFrequency || hz > maxLevelFrequency {
			return
		}
		state := r.state()
		if sweep.control == "level" {
			state.level = referenceLevel
		} else {
			state.soloLevel = referenceLevel
		}
		bin := referenceBin{state, hz}
		if windows[bin] == nil {
			windows[bin] = make(map[string]float64)
		}
		windows[bin][position] = r.number("output_left_dbfs")
	}); err != nil {
		return err
	}
	for bin, levels := range windows {
		reference, ok := levels[referenceLevel]
		if !ok || len(levels) < 2 {
			continue
		}
		model, mode := slices.Index(models, bin.state.model), slices.Index(gainModes, bin.state.mode)
		if model < 0 || mode < 0 {
			return fmt.Errorf("%s: unknown amp or gain mode in volume sweep: %q, %q", directory, bin.state.model, bin.state.mode)
		}
		for position, value := range levels {
			key := fmt.Sprintf("%d/%d/%s/%s", model, mode, sweep.parameter, position)
			differences[key] = append(differences[key], value-reference)
		}
	}
	return nil
}
