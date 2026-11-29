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

// Relative subtracts reference gain on the receiver's frequency grid. Both
// readings must be usable. Use captures with matched signals and routing.
func (curve Curve) Relative(reference Curve) Curve {
	return curve.combine(reference, func(signal, ref float64) float64 { return signal - ref })
}

// Cascade adds two responses in dB on the first curve's grid. This estimates
// serial blocks when their measured magnitudes apply at the operating level.
func (curve Curve) Cascade(next Curve) Curve {
	return curve.combine(next, func(first, second float64) float64 { return first + second })
}

func (curve Curve) combine(other Curve, combine func(float64, float64) float64) Curve {
	points := make(Curve, len(curve))
	for i, point := range curve {
		points[i].Hz = point.Hz
		value, valid := other.At(point.Hz)
		if point.Usable && valid {
			points[i].DB = combine(point.DB, value)
			points[i].Usable = true
		}
	}
	return points
}

// Bilinear interpolates a rectangular 2-by-2 calibration cell in dB. Corners
// are indexed [y][x]. Fractions x and y are in [0, 1] on the caller's chosen
// axes, for example gain knob position and log input drive. Zero-weight corners
// may be absent. Unsupported frequencies stay unusable. The result uses the
// first contributing corner's grid.
func Bilinear(corners [2][2]Curve, x, y float64) (Curve, error) {
	if !finite(x) || !finite(y) || x < 0 || x > 1 || y < 0 || y > 1 {
		return nil, errors.New("calibration fractions must be in [0, 1]")
	}
	weighted := [2][2]float64{
		{(1 - x) * (1 - y), x * (1 - y)},
		{(1 - x) * y, x * y},
	}
	var grid Curve
	for row, weights := range weighted {
		for col, weight := range weights {
			if weight == 0 {
				continue
			}
			if len(corners[row][col]) == 0 {
				return nil, errors.New("calibration cell is missing a contributing corner")
			}
			if grid == nil {
				grid = corners[row][col]
			}
		}
	}
	result := make(Curve, len(grid))
	for i, point := range grid {
		var level float64
		usable := true
		for row, weights := range weighted {
			for col, weight := range weights {
				if weight > 0 {
					db, valid := corners[row][col].At(point.Hz)
					usable = usable && valid
					level += db * weight
				}
			}
		}
		result[i] = CurvePoint{point.Hz, level, usable}
	}
	return result, nil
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
// the inclusive frequency band. An insufficient overlap returns an error and
// the overlap count. Use held-out measurements to assess a calibration.
func Compare(predicted, measured Curve, minHz, maxHz float64, minBins int) (Comparison, error) {
	if err := validateComparison(minHz, maxHz, minBins); err != nil {
		return Comparison{}, err
	}
	var differences []float64
	for _, sample := range measured {
		if sample.Usable && sample.Hz >= minHz && sample.Hz <= maxHz {
			if prediction, valid := predicted.At(sample.Hz); valid {
				differences = append(differences, prediction-sample.DB)
			}
		}
	}
	result := Comparison{Bins: len(differences)}
	if result.Bins < minBins {
		return result, errors.New("insufficient usable frequencies in comparison band")
	}
	slices.Sort(differences)
	result.MedianOffsetDB = quantileSorted(differences, medianPercentile)
	shape := make([]float64, len(differences))
	for i, difference := range differences {
		shape[i] = math.Abs(difference - result.MedianOffsetDB)
		differences[i] = math.Abs(difference)
	}
	slices.Sort(differences)
	slices.Sort(shape)
	result.P95ErrorDB = quantileSorted(differences, responsePercentile)
	result.P95ShapeErrorDB = quantileSorted(shape, responsePercentile)
	return result, nil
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
