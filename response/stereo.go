package response

import (
	"errors"
	"math"
	"math/cmplx"
	"slices"
	"sort"
)

const (
	stereoChannels               = 2
	defaultPhaseToleranceDegrees = 5
	halfRevolutionDegrees        = 180
)

// StereoFlags identifies why an interchannel response is unavailable.
type StereoFlags uint8

const (
	StereoChannelAUnusable StereoFlags = 1 << iota
	StereoChannelBUnusable
	StereoPhaseUnstable
	StereoPhaseRepeatMismatch
	StereoReferenceUnusable
)

// StereoPoint holds the complex response of channel A divided by channel B
// at one excited frequency. PhaseDegrees is wrapped to [-180, 180]. GainDB,
// phase and the complex components are defined only when Flags is zero.
type StereoPoint struct {
	Hz           float64
	GainDB       float64
	PhaseDegrees float64
	Real, Imag   float64
	Flags        StereoFlags
}

// Complex returns the A/B ratio and whether it passed the measurement checks.
func (point StereoPoint) Complex() (complex128, bool) {
	return complex(point.Real, point.Imag), point.Flags == 0
}

// StereoCurve holds A/B transfer points in ascending frequency order. Phase
// applies between channels recorded in the same capture. For a route-corrected
// response use [StereoCurve.Relative] with a THRU recording.
type StereoCurve []StereoPoint

// Relative divides each complex A/B point by its corresponding reference point.
// Use an adjacent THRU capture with identical playback channels, frequencies,
// routing and recording gains. Only exactly matching, usable bins qualify.
func (curve StereoCurve) Relative(reference StereoCurve) StereoCurve {
	return buildStereoCurve(len(curve), func(i int) StereoPoint {
		point := curve[i]
		ref, found := reference.at(point.Hz)
		if !found || ref.Flags != 0 {
			return StereoPoint{Hz: point.Hz, Flags: point.Flags | StereoReferenceUnusable}
		}
		if point.Flags != 0 {
			return StereoPoint{Hz: point.Hz, Flags: point.Flags}
		}
		phase := cmplx.Rect(1, (point.PhaseDegrees-ref.PhaseDegrees)*math.Pi/halfRevolutionDegrees)
		return stereoPoint(point.Hz, point.GainDB-ref.GainDB, phase)
	})
}

func (curve StereoCurve) at(hz float64) (StereoPoint, bool) {
	i := sort.Search(len(curve), func(i int) bool { return curve[i].Hz >= hz })
	if i < len(curve) && curve[i].Hz == hz {
		return curve[i], true
	}
	return StereoPoint{}, false
}

// StereoComparison summarizes absolute gain error and the shortest difference
// between wrapped phases at usable, exactly matching frequencies.
type StereoComparison struct {
	Bins                 int
	P95GainErrorDB       float64
	P95PhaseErrorDegrees float64
}

// CompareStereo scores two A/B curves in an inclusive frequency band. An
// insufficient overlap returns the overlap count and an error.
func CompareStereo(prediction, measured StereoCurve, minHz, maxHz float64, minBins int) (StereoComparison, error) {
	if err := validateComparison(minHz, maxHz, minBins); err != nil {
		return StereoComparison{}, err
	}
	gainErrors, phaseErrors := stereoErrors(prediction, measured, minHz, maxHz)
	result := StereoComparison{Bins: len(gainErrors)}
	if result.Bins < minBins {
		return result, errors.New("insufficient usable frequencies in comparison band")
	}
	slices.Sort(gainErrors)
	slices.Sort(phaseErrors)
	result.P95GainErrorDB = quantileSorted(gainErrors, responsePercentile)
	result.P95PhaseErrorDegrees = quantileSorted(phaseErrors, responsePercentile)
	return result, nil
}

func stereoErrors(prediction, measured StereoCurve, minHz, maxHz float64) ([]float64, []float64) {
	var gainErrors, phaseErrors []float64
	for _, point := range measured {
		if point.Flags != 0 || point.Hz < minHz || point.Hz > maxHz {
			continue
		}
		pred, found := prediction.at(point.Hz)
		if found && pred.Flags == 0 {
			gainErrors = append(gainErrors, math.Abs(pred.GainDB-point.GainDB))
			delta := math.Remainder(pred.PhaseDegrees-point.PhaseDegrees, twoSided*halfRevolutionDegrees)
			phaseErrors = append(phaseErrors, math.Abs(delta))
		}
	}
	return gainErrors, phaseErrors
}

func stereoPoint(hz, gainDB float64, phase complex128) StereoPoint {
	ratio := cmplx.Rect(math.Pow(decibelBase, gainDB/amplitudeDecibels), cmplx.Phase(phase))
	return StereoPoint{Hz: hz, GainDB: gainDB, PhaseDegrees: phaseDegrees(phase), Real: real(ratio), Imag: imag(ratio)}
}

func stereoCurve(a, b Channel, signal, repeat [stereoChannels][]complex128, options Options) StereoCurve {
	return buildStereoCurve(len(a.Points), func(i int) StereoPoint {
		pointA, pointB := a.Points[i], b.Points[i]
		point := StereoPoint{Hz: pointA.Hz}
		if pointA.Reading.Flags != 0 {
			point.Flags |= StereoChannelAUnusable
		}
		if pointB.Reading.Flags != 0 {
			point.Flags |= StereoChannelBUnusable
		}
		if point.Flags == 0 {
			phase, stable := stereoPhase(signal, i, options)
			if !stable {
				point.Flags |= StereoPhaseUnstable
			}
			if options.Repeat {
				repeatPhase, repeatStable := stereoPhase(repeat, i, options)
				if !repeatStable {
					point.Flags |= StereoPhaseUnstable
				} else if stable && math.Abs(phaseDegrees(phase*cmplx.Conj(repeatPhase))) > options.PhaseToleranceDegrees {
					point.Flags |= StereoPhaseRepeatMismatch
				}
			}
			if point.Flags == 0 {
				point = stereoPoint(point.Hz, pointA.GainDB-pointB.GainDB, phase)
			}
		}
		return point
	})
}

func buildStereoCurve(count int, pointAt func(int) StereoPoint) StereoCurve {
	points := make(StereoCurve, count)
	for i := range points {
		points[i] = pointAt(i)
	}
	return points
}

func stereoPhase(channels [stereoChannels][]complex128, bin int, options Options) (complex128, bool) {
	start := bin * options.Windows
	end := start + options.Windows
	left, right := channels[0][start:end], channels[1][start:end]
	mean, ok := meanStereoPhase(left, right)
	if !ok {
		return 0, false
	}
	return mean, phaseWindowsAgree(left, right, mean, options.PhaseToleranceDegrees)
}

func meanStereoPhase(left, right []complex128) (complex128, bool) {
	var sum complex128
	for i, phase := range left {
		sum += phase * cmplx.Conj(right[i])
	}
	magnitude := cmplx.Abs(sum)
	if magnitude == 0 {
		return 0, false
	}
	return sum / complex(magnitude, 0), true
}

func phaseWindowsAgree(left, right []complex128, mean complex128, toleranceDegrees float64) bool {
	for i, phase := range left {
		phasor := phase * cmplx.Conj(right[i])
		if phasor == 0 || math.Abs(phaseDegrees(phasor*cmplx.Conj(mean))) > toleranceDegrees {
			return false
		}
	}
	return true
}

func phaseDegrees(value complex128) float64 {
	return cmplx.Phase(value) * halfRevolutionDegrees / math.Pi
}
