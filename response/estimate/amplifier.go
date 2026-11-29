package estimate

import (
	"fmt"
	"math"
	"sort"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/response"
)

const (
	minimumLevelAnchors = 2
	toneCenter          = 50
	toneQuarter         = 25
	toneThreeQuarters   = 75
	toneMax             = 100
	nominalLevel        = 50
	fullLevel           = 100
	quarterLevel        = 25
	threeQuarterLevel   = 75
	levelStepDB         = 0.3
)

var baselineGains = []int{0, 20, 60, 90, 120}
var toneGains = []int{20, 60, 120}
var volumeKnots = []int{0, quarterLevel, nominalLevel, threeQuarterLevel, fullLevel}
var tonePairs = [][2]int{{0, 1}, {0, 2}, {1, 2}}

type bracket struct {
	low, high int
	weight    float64
}

func bounds(axis []int, value int) bracket {
	if len(axis) == 0 {
		return bracket{}
	}
	index := sort.SearchInts(axis, value)
	if index == len(axis) {
		return bracket{low: axis[index-1], high: axis[index-1]}
	}
	if index == 0 || axis[index] == value {
		return bracket{low: axis[index], high: axis[index]}
	}
	low, high := axis[index-1], axis[index]
	return bracket{low: low, high: high, weight: float64(value-low) / float64(high-low)}
}

func (b bracket) apply(sample func(int) (float64, bool)) (float64, bool) {
	lo, ok := sample(b.low)
	if b.low == b.high {
		return lo, ok
	}
	hi, highOK := sample(b.high)
	return lo + b.weight*(hi-lo), ok && highOK
}

func (data *calibration) anchors(a *ampSettings, knots []int) map[int]ampAnchor {
	result := make(map[int]ampAnchor, len(knots))
	for _, g := range knots {
		key := fmt.Sprintf("%d/%d/%d/%d", a.Model, a.GainMode, soloIndex(a.Solo), g)
		if candidate, ok := data.Amp[key]; ok && len(candidate.Base) > 0 {
			result[g] = candidate
		}
	}
	return result
}

func soloIndex(solo bool) int {
	if solo {
		return 1
	}
	return 0
}

func presentKnots(axis []int, anchors map[int]ampAnchor) []int {
	result := make([]int, 0, len(axis))
	for _, k := range axis {
		if _, ok := anchors[k]; ok {
			result = append(result, k)
		}
	}
	return result
}

func packedAt(values []int16, i int) (float64, bool) {
	if i >= len(values) || values[i] == missing {
		return 0, false
	}
	return float64(values[i]) / dbScale, true
}

func (data *calibration) level(a *ampSettings, parameter string, position int) float64 {
	samples := make(map[int]float64, len(volumeKnots))
	var available []int
	for _, value := range volumeKnots {
		key := fmt.Sprintf("%d/%d/%s/%d", a.Model, a.GainMode, parameter, value)
		if db, ok := data.Volume[key]; ok {
			samples[value] = float64(db) / dbScale
			available = append(available, value)
		}
	}
	if len(available) < minimumLevelAnchors {
		return float64(position-nominalLevel) * levelStepDB
	}
	b := bounds(available, position)
	db, _ := b.apply(func(n int) (float64, bool) { return samples[n], true })
	return db
}

type toneTerm struct {
	values   []int16
	weight   float64
	required bool
}

type toneAdjustment struct {
	knobs [3]int
}

func (adjust toneAdjustment) terms(anchor ampAnchor) []toneTerm {
	var terms []toneTerm
	for control, value := range adjust.knobs {
		if value == toneCenter {
			continue
		}
		steps := []int{0, toneCenter, toneMax}
		quarter := anchor.Tone[toneKey(control, toneQuarter)]
		threeQuarters := anchor.Tone[toneKey(control, toneThreeQuarters)]
		if len(quarter) > 0 && len(threeQuarters) > 0 {
			steps = []int{0, toneQuarter, toneCenter, toneThreeQuarters, toneMax}
		}
		b := bounds(steps, value)
		if b.low != toneCenter {
			terms = append(terms, toneTerm{anchor.Tone[toneKey(control, b.low)], 1 - b.weight, true})
		}
		if b.high != toneCenter && b.low != b.high {
			terms = append(terms, toneTerm{anchor.Tone[toneKey(control, b.high)], b.weight, true})
		}
	}
	var sides [3]int
	var weights [3]float64
	for j, knob := range adjust.knobs {
		sides[j] = toneMax
		if knob < toneCenter {
			sides[j] = 0
		}
		weights[j] = math.Abs(float64(knob-toneCenter)) / toneCenter
	}
	for _, pair := range tonePairs {
		weight := weights[pair[0]] * weights[pair[1]]
		if weight == 0 {
			continue
		}
		corner := [3]int{toneCenter, toneCenter, toneCenter}
		corner[pair[0]] = sides[pair[0]]
		corner[pair[1]] = sides[pair[1]]
		terms = append(terms, interactionTerm(anchor, corner, weight))
	}
	weight := weights[0] * weights[1] * weights[2]
	if weight > 0 {
		terms = append(terms, interactionTerm(anchor, sides, weight))
	}
	return terms
}

func toneKey(control, position int) string {
	return fmt.Sprintf("%d/%d", control, position)
}

func interactionTerm(anchor ampAnchor, corner [3]int, weight float64) toneTerm {
	key := fmt.Sprintf("%d/%d/%d", corner[0], corner[1], corner[2])
	return toneTerm{values: anchor.Correction[key], weight: weight}
}

func toneAt(terms []toneTerm, frequencyIndex int) (float64, bool) {
	var db float64
	for _, term := range terms {
		delta, ok := packedAt(term.values, frequencyIndex)
		if !ok && term.required {
			return 0, false
		}
		db += term.weight * delta
	}
	return db, true
}

func (data *calibration) amplifier(a *ampSettings) response.Curve {
	if a == nil {
		return nil
	}
	if a.Model == int(amp.Thru) {
		return flatCurve()
	}
	base := data.anchors(a, baselineGains)
	tones := data.anchors(a, toneGains)
	baseGains := presentKnots(baselineGains, base)
	tonePositions := presentKnots(toneGains, tones)
	if len(baseGains) == 0 || len(tonePositions) == 0 {
		return nil
	}
	baseline, tone := bounds(baseGains, a.Gain), bounds(tonePositions, a.Gain)
	adjust := toneAdjustment{knobs: [3]int{a.Bass, a.Middle, a.Treble}}
	terms := map[int][]toneTerm{tone.low: adjust.terms(tones[tone.low])}
	if tone.high != tone.low {
		terms[tone.high] = adjust.terms(tones[tone.high])
	}
	level := data.level(a, "amp", a.Level)
	if a.Solo {
		level += data.level(a, "solo", a.SoloLevel)
	}
	normalized := make(map[int]float64, len(base))
	for gain, anchor := range base {
		normalized[gain] = data.level(a, "amp", anchor.Level)
	}
	return curveFor(data.AmpHz, func(i int) (float64, bool) {
		center, valid := baseline.apply(func(gain int) (float64, bool) {
			db, ok := packedAt(base[gain].Base, i)
			return db - normalized[gain], ok
		})
		if !valid {
			return 0, false
		}
		delta, valid := tone.apply(func(gain int) (float64, bool) {
			return toneAt(terms[gain], i)
		})
		return center + delta + level, valid
	})
}
