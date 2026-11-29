package response

import (
	"errors"
	"math"
	"slices"
	"sort"
)

const (
	responsePercentile = 0.95
	medianPercentile   = 0.5
)

// CurvePoint holds a magnitude in dB. A point with Usable false represents a
// frequency that could not be qualified, and its DB field is undefined.
type CurvePoint struct {
	Hz     float64
	DB     float64
	Usable bool
}

// Curve is a frequency grid in ascending Hz. Build it with [Channel.Curve]
// or keep frequencies strictly increasing, positive and finite. Values are
// interpolated in dB against log frequency between adjacent usable points.
// Operations that combine curves retain the contributing frequencies within
// the first curve's range so that interpolation preserves gaps.
type Curve []CurvePoint

// Curve returns the output-to-stimulus magnitude response for a channel.
func (channel Channel) Curve() Curve {
	curve := make(Curve, len(channel.Points))
	for i, point := range channel.Points {
		curve[i] = CurvePoint{point.Hz, point.GainDB, point.Reading.Flags == 0}
	}
	return curve
}

// At returns the interpolated gain at hz. The boolean is false outside the
// measured range or if either bounding point is unusable.
func (curve Curve) At(hz float64) (float64, bool) {
	i := sort.Search(len(curve), func(i int) bool { return curve[i].Hz >= hz })
	if i == len(curve) || !finite(hz) {
		return 0, false
	}
	hi := curve[i]
	if hi.Hz == hz {
		return hi.DB, hi.Usable
	}
	if i == 0 || !hi.Usable || !curve[i-1].Usable {
		return 0, false
	}
	lo := curve[i-1]
	weight := (math.Log(hz) - math.Log(lo.Hz)) / (math.Log(hi.Hz) - math.Log(lo.Hz))
	return blend(lo.DB, hi.DB, weight), true
}

// Relative subtracts usable reference gain from usable receiver gain.
// Use captures with matched signals and routing.
func (curve Curve) Relative(reference Curve) Curve {
	return curve.combine(reference, func(signal, ref float64) float64 { return signal - ref })
}

// Cascade adds two usable responses in dB. This estimates serial blocks
// when their measured magnitudes apply at the operating level.
func (curve Curve) Cascade(next Curve) Curve {
	return curve.combine(next, func(first, second float64) float64 { return first + second })
}

func (curve Curve) combine(other Curve, combine func(float64, float64) float64) Curve {
	return curveOnGrid(mergedGrid(curve, other), func(hz float64) (float64, bool) {
		first, firstUsable := curve.At(hz)
		second, secondUsable := other.At(hz)
		if !firstUsable || !secondUsable {
			return 0, false
		}
		return combine(first, second), true
	})
}

func curveOnGrid(grid []float64, levelAt func(float64) (float64, bool)) Curve {
	points := make(Curve, len(grid))
	for i, hz := range grid {
		level, usable := levelAt(hz)
		points[i] = CurvePoint{hz, level, usable}
	}
	return points
}

func mergedGrid(first Curve, others ...Curve) []float64 {
	if len(first) == 0 {
		return nil
	}
	minHz, maxHz := first[0].Hz, first[len(first)-1].Hz
	frequencies := appendFrequenciesInBand(make([]float64, 0, len(first)), first, minHz, maxHz)
	for _, curve := range others {
		frequencies = appendFrequenciesInBand(frequencies, curve, minHz, maxHz)
	}
	slices.Sort(frequencies)
	return slices.Compact(frequencies)
}

func appendFrequenciesInBand(frequencies []float64, curve Curve, minHz, maxHz float64) []float64 {
	for _, point := range curve {
		if point.Hz >= minHz && point.Hz <= maxHz {
			frequencies = append(frequencies, point.Hz)
		}
	}
	return frequencies
}

// Bilinear interpolates a rectangular 2-by-2 calibration cell in dB. Corners
// are indexed [y][x]. Fractions x and y are in [0, 1] on the caller's chosen
// axes, for example gain knob position and log input drive. Zero-weight corners
// may be absent. The result stays within the first contributing corner's
// frequency range, with gaps wherever a contributing corner is unusable.
func Bilinear(corners [2][2]Curve, x, y float64) (Curve, error) {
	if !finite(x) || !finite(y) || x < 0 || x > 1 || y < 0 || y > 1 {
		return nil, errors.New("calibration fractions must be in [0, 1]")
	}
	weights := [2][2]float64{
		{(1 - x) * (1 - y), x * (1 - y)},
		{(1 - x) * y, x * y},
	}
	contributing, err := contributingCorners(corners, weights)
	if err != nil {
		return nil, err
	}
	return curveOnGrid(contributing.frequencyGrid(), contributing.weightedLevelAt), nil
}

type weightedCorner struct {
	curve  Curve
	weight float64
}

type weightedCorners []weightedCorner

func contributingCorners(corners [2][2]Curve, weights [2][2]float64) (weightedCorners, error) {
	var contributing weightedCorners
	for row, rowWeights := range weights {
		for col, weight := range rowWeights {
			if weight == 0 {
				continue
			}
			if len(corners[row][col]) == 0 {
				return nil, errors.New("calibration cell is missing a contributing corner")
			}
			contributing = append(contributing, weightedCorner{corners[row][col], weight})
		}
	}
	return contributing, nil
}

func (corners weightedCorners) frequencyGrid() []float64 {
	curves := make([]Curve, len(corners)-1)
	for i, corner := range corners[1:] {
		curves[i] = corner.curve
	}
	return mergedGrid(corners[0].curve, curves...)
}

func (corners weightedCorners) weightedLevelAt(hz float64) (float64, bool) {
	var level float64
	usable := true
	for _, corner := range corners {
		db, valid := corner.curve.At(hz)
		usable = usable && valid
		level += db * corner.weight
	}
	return level, usable
}

// Comparison summarizes prediction minus measurement on the measurement grid,
// giving equal weight to each compared frequency. The two P95 metrics are
// absolute errors before and after removing the median level offset.
type Comparison struct {
	Bins            int
	MedianOffsetDB  float64
	P95ErrorDB      float64
	P95ShapeErrorDB float64
}

// Compare scores a predicted or reference curve against a measured curve in
// the inclusive frequency band. Each usable measured point with a usable
// prediction counts toward minBins, including interpolated predictions. If
// too few points qualify, Compare returns the count and an error. Use held-out
// measurements to assess a calibration.
func Compare(predicted, measured Curve, minHz, maxHz float64, minBins int) (Comparison, error) {
	if err := validateComparison(minHz, maxHz, minBins); err != nil {
		return Comparison{}, err
	}
	differences := magnitudeDifferences(predicted, measured, minHz, maxHz)
	result := Comparison{Bins: len(differences)}
	if result.Bins < minBins {
		return result, errors.New("insufficient usable frequencies in comparison band")
	}
	slices.Sort(differences)
	result.MedianOffsetDB = quantileSorted(differences, medianPercentile)
	result.P95ErrorDB, result.P95ShapeErrorDB = magnitudeErrorPercentiles(differences, result.MedianOffsetDB)
	return result, nil
}

func magnitudeDifferences(predicted, measured Curve, minHz, maxHz float64) []float64 {
	var differences []float64
	for _, sample := range measured {
		if sample.Usable && sample.Hz >= minHz && sample.Hz <= maxHz {
			if prediction, valid := predicted.At(sample.Hz); valid {
				differences = append(differences, prediction-sample.DB)
			}
		}
	}
	return differences
}

func magnitudeErrorPercentiles(differences []float64, offset float64) (float64, float64) {
	shape := make([]float64, len(differences))
	for i, difference := range differences {
		shape[i] = math.Abs(difference - offset)
		differences[i] = math.Abs(difference)
	}
	slices.Sort(differences)
	slices.Sort(shape)
	return quantileSorted(differences, responsePercentile), quantileSorted(shape, responsePercentile)
}

func quantileSorted(values []float64, fraction float64) float64 {
	index := fraction * float64(len(values)-1)
	i := int(index)
	return blend(values[i], values[min(i+1, len(values)-1)], index-float64(i))
}

func blend(first, last, fraction float64) float64 {
	return first + (last-first)*fraction
}

func validateComparison(minHz, maxHz float64, minBins int) error {
	if !finite(minHz) || !finite(maxHz) || minHz < 0 || maxHz < minHz || minBins < 1 {
		return errors.New("invalid comparison band or minimum bin count")
	}
	return nil
}
