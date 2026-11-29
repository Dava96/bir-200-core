package main

import (
	"fmt"
	"math"

	"github.com/Dava96/bir-200-core/cabinet"
)

const (
	cabinetResponse         = "dense-response-retest/dense-factory-cabinet-responses.csv"
	minCabinetHz            = 20
	maxCabinetHz            = 20000
	cabinetFrequencyBuckets = 500
	cabinetSampleWidth      = 2
)

type cabinetSample struct {
	hz        float64
	db, phase int16
}

func (m measurements) cabinets() ([]float64, map[int][]int16, error) {
	raw := make(map[int][]cabinetSample)
	if err := m.rows(cabinetResponse, func(r *csvRow) {
		hz := r.number(frequencyColumn)
		if hz < minCabinetHz || hz > maxCabinetHz {
			return
		}
		selection := r.integer("cabinet_selection")
		raw[selection] = append(raw[selection], cabinetSample{hz, r.packed("response_db"), r.packed("relative_phase_deg")})
	}); err != nil {
		return nil, nil, err
	}
	const factoryCount = int(cabinet.LastFactory - cabinet.FirstFactory + 1)
	reference := raw[int(cabinet.FirstFactory)]
	if len(raw) != factoryCount || len(reference) == 0 {
		return nil, nil, fmt.Errorf("%s: expected %d factory cabinet traces on a shared frequency grid", cabinetResponse, factoryCount)
	}
	grid, selected := cabinetGrid(reference)
	curves := make(map[int][]int16, len(raw))
	for selection := int(cabinet.FirstFactory); selection <= int(cabinet.LastFactory); selection++ {
		trace := raw[selection]
		if !sameCabinetGrid(reference, trace) {
			return nil, nil, fmt.Errorf("%s: cabinet %d does not match the reference frequency grid", cabinetResponse, selection)
		}
		curves[selection] = packCabinet(trace, selected)
	}
	return grid, curves, nil
}

func sameCabinetGrid(reference, trace []cabinetSample) bool {
	if len(reference) != len(trace) {
		return false
	}
	for i, point := range trace {
		if point.hz != reference[i].hz {
			return false
		}
	}
	return true
}

func cabinetGrid(trace []cabinetSample) ([]float64, []int) {
	grid := []float64{trace[0].hz}
	selected := []int{0}
	lastBucket := cabinetBucket(trace[0].hz)
	for index, point := range trace[1:] {
		bucket := cabinetBucket(point.hz)
		if bucket != lastBucket || index+1 == len(trace)-1 {
			grid = append(grid, point.hz)
			selected = append(selected, index+1)
		}
		lastBucket = bucket
	}
	return grid, selected
}

func cabinetBucket(hz float64) float64 {
	const span = float64(maxCabinetHz) / minCabinetHz
	return math.RoundToEven(cabinetFrequencyBuckets * math.Log(hz/minCabinetHz) / math.Log(span))
}

func packCabinet(trace []cabinetSample, selected []int) []int16 {
	packed := make([]int16, 0, len(selected)*cabinetSampleWidth)
	start := 0
	for _, end := range selected {
		db, phase := trace[end].db, trace[end].phase
		for _, point := range trace[start : end+1] {
			if point.db == missing {
				db, phase = missing, missing
				break
			}
		}
		packed = append(packed, db, phase)
		start = end + 1
	}
	return packed
}
