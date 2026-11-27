package wav

import (
	"encoding/binary"
	"fmt"
	"math"
)

// The number and width in bytes of the device's little-endian coefficient words.
const (
	CoefficientWordCount = 3354
	CoefficientWordBytes = 4
	tapCount             = 1640
	headFrames           = 4080
	filterRadius         = 100
	tailSections         = 24
	tailWindow           = 2880
	tailStride           = 72
	positionScale        = 16384
	thresholdEpsilon     = 1e-15
	decimation           = 2
	modelPi              = 3.14159265358979
	modelRate            = 96000
	filterHalf           = 0.5
)

func convertSamples(samples []float64, sampleRate, discarded int) ([]byte, error) {
	resampled, err := resampleImpulseResponse(samples, sampleRate)
	if err != nil {
		return nil, err
	}
	if err := normalizeImpulseResponse(resampled); err != nil {
		return nil, err
	}
	impulse := decimateImpulseResponse(resampled)
	head := impulse[:min(len(impulse), headFrames)]
	last := selectImpulseResponseTaps(head)
	model := modelImpulseResponseTail(impulse, last)
	delay := int(float64(discarded) * modelRate / float64(sampleRate))
	return model.encode(head, delay)
}

func decimateImpulseResponse(samples []float64) []float64 {
	kernel := decimationKernel()
	out := make([]float64, len(samples))
	for i := 0; i < len(samples); i += decimation {
		begin, end := max(0, i-filterRadius), min(len(samples), i+filterRadius+1)
		weights := kernel[begin-i+filterRadius:]
		out[i] = weightedSampleSum(samples[begin:end], weights)
	}
	return out
}

func selectImpulseResponseTaps(head []float64) int {
	threshold := tapMagnitudeThreshold(head)
	last := 0
	for i, v := range head {
		if math.Abs(v) <= threshold {
			head[i] = 0
		} else {
			last = i
		}
	}
	return last
}

type tail struct {
	end   [tailSections]int
	start [tailSections]int
	gain  [tailSections]float64
}

func crossing(samples []float64, index int, rising bool) bool {
	if rising {
		return samples[index] >= 0 && samples[index-decimation] < 0
	}
	return samples[index] <= 0 && samples[index-decimation] > 0
}

func modelImpulseResponseTail(samples []float64, last int) tail {
	var model tail
	end, rising := lastTailCrossing(samples, last)
	model.end[0] = end
	for section := range tailSections {
		begin := max(decimation, last-tailWindow+section*tailStride)
		source := nextTailCrossing(samples, begin, last, rising)
		if source >= last {
			continue
		}
		model.start[section] = source
		width := model.end[0] - source
		target := model.end[section]
		if section+1 < tailSections {
			model.end[section+1] = min(len(samples), target+width)
		}
		if width > 0 {
			sourceMagnitude := sumMagnitude(samples[source:model.end[0]])
			if sourceMagnitude > 0 {
				model.gain[section] = sumMagnitude(samples[target:min(len(samples), target+width)]) / sourceMagnitude
			}
		}
	}
	return model
}

func sumMagnitude(samples []float64) float64 {
	var sum float64
	for _, v := range samples {
		sum += math.Abs(v)
	}
	return sum
}

func (m tail) encode(head []float64, delay int) ([]byte, error) {
	var words [CoefficientWordCount]float32
	if err := encodeTapValuesAndPositions(words[:], head[:m.end[0]]); err != nil {
		return nil, err
	}
	m.encodeSections(words[:])
	words[len(words)-2] = float32(delay)
	words[len(words)-1] = 1
	return serializeCoefficients(words[:])
}

func serializeCoefficients(words []float32) ([]byte, error) {
	result := make([]byte, CoefficientWordCount*CoefficientWordBytes)
	for i, w := range words {
		if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
			return nil, fmt.Errorf("impulse response coefficient %d is not finite", i)
		}
		binary.LittleEndian.PutUint32(result[i*CoefficientWordBytes:], math.Float32bits(w))
	}
	return result, nil
}

func decimationKernel() [filterRadius*2 + 1]float64 {
	var kernel [filterRadius*2 + 1]float64
	for i := range kernel {
		delta := float64(i-filterRadius) * modelPi
		x := delta * filterHalf
		sinc := 1.0
		if x != 0 {
			sinc = math.Sin(x) / x
		}
		window := filterHalf + filterHalf*math.Cos(delta/filterRadius)
		kernel[i] = sinc * window
	}
	return kernel
}

func weightedSampleSum(samples, weights []float64) float64 {
	var sum float64
	for j, v := range samples {
		sum += v * weights[j]
	}
	return sum
}

func tapMagnitudeThreshold(head []float64) float64 {
	lower, upper := 0.0, 1.0
	var threshold float64
	for {
		threshold = (lower + upper) * filterHalf
		count := countTapsAbove(head, threshold)
		if count == tapCount {
			break
		}
		if count > tapCount {
			lower = threshold
		} else {
			upper = threshold
		}
		if upper-lower < thresholdEpsilon {
			threshold = upper
			break
		}
		if threshold < thresholdEpsilon {
			break
		}
	}
	return threshold
}

func countTapsAbove(head []float64, threshold float64) int {
	count := 0
	for _, v := range head {
		if math.Abs(v) > threshold {
			count++
		}
	}
	return count
}

func lastTailCrossing(samples []float64, last int) (int, bool) {
	for i := last; i >= decimation && i > last-tailWindow; i-- {
		if crossing(samples, i, true) {
			return i, true
		}
		if crossing(samples, i, false) {
			return i, false
		}
	}
	return 0, false
}

func nextTailCrossing(samples []float64, begin, last int, rising bool) int {
	source := begin
	for source < last && !crossing(samples, source, rising) {
		source++
	}
	return source
}

func encodeTapValuesAndPositions(words []float32, head []float64) error {
	timeOffsets := words[tapCount : 2*tapCount]
	for i := range timeOffsets {
		timeOffsets[i] = float32(headFrames) / positionScale
	}
	count := 0
	for i, value := range head {
		if value != 0 {
			if count == tapCount {
				return fmt.Errorf("impulse exceeds %d stored taps", tapCount)
			}
			words[count] = float32(value)
			timeOffsets[count] = float32(i) / positionScale
			count++
		}
	}
	if count == 0 {
		return fmt.Errorf("impulse response contains no encodable filter taps")
	}
	return nil
}

func (m tail) encodeSections(words []float32) {
	const tailOffset = 2 * tapCount
	for i := range tailSections {
		words[tailOffset+i] = float32(max(1, m.end[i]-decimation))
		words[tailOffset+tailSections+i] = float32(m.start[i]) / positionScale
		words[tailOffset+2*tailSections+i] = float32(m.gain[i])
	}
}
