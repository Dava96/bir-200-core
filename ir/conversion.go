package ir

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	irTapCount         = 1640
	irHeadFrames       = 4080
	irFilterRadius     = 100
	irTailSections     = 24
	irTailWindow       = 2880
	irTailStride       = 72
	irPositionScale    = 16384
	irThresholdEpsilon = 1e-15
	irDecimation       = 2
	irModelPi          = 3.14159265358979
	irModelRate        = 96000
	irFilterHalf       = 0.5
)

func convertSamples(samples []float64, sampleRate, discarded int) ([]byte, error) {
	resampled, err := resampleIR(samples, sampleRate)
	if err != nil {
		return nil, err
	}
	if err := normalizeIR(resampled); err != nil {
		return nil, err
	}
	impulse := decimateIR(resampled)
	head := impulse[:min(len(impulse), irHeadFrames)]
	last := selectIRTaps(head)
	model := modelIRTail(impulse, last)
	delay := int(float64(discarded) * irModelRate / float64(sampleRate))
	return model.encode(head, delay)
}

func decimateIR(samples []float64) []float64 {
	var kernel [irFilterRadius*2 + 1]float64
	for i := range kernel {
		delta := float64(i-irFilterRadius) * irModelPi
		x := delta * irFilterHalf
		sinc := 1.0
		if x != 0 {
			sinc = math.Sin(x) / x
		}
		window := irFilterHalf + irFilterHalf*math.Cos(delta/irFilterRadius)
		kernel[i] = sinc * window
	}
	out := make([]float64, len(samples))
	for i := 0; i < len(samples); i += irDecimation {
		begin, end := max(0, i-irFilterRadius), min(len(samples), i+irFilterRadius+1)
		weights := kernel[begin-i+irFilterRadius:]
		var sum float64
		for j, v := range samples[begin:end] {
			sum += v * weights[j]
		}
		out[i] = sum
	}
	return out
}

func selectIRTaps(head []float64) int {
	lower, upper := 0.0, 1.0
	var threshold float64
	for {
		threshold = (lower + upper) * irFilterHalf
		count := 0
		for _, v := range head {
			if math.Abs(v) > threshold {
				count++
			}
		}
		if count == irTapCount {
			break
		}
		if count > irTapCount {
			lower = threshold
		} else {
			upper = threshold
		}
		if upper-lower < irThresholdEpsilon {
			threshold = upper
			break
		}
		if threshold < irThresholdEpsilon {
			break
		}
	}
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

type irTail struct {
	end   [irTailSections]int
	start [irTailSections]int
	gain  [irTailSections]float64
}

func irCrossing(samples []float64, index int, rising bool) bool {
	if rising {
		return samples[index] >= 0 && samples[index-irDecimation] < 0
	}
	return samples[index] <= 0 && samples[index-irDecimation] > 0
}

func modelIRTail(samples []float64, last int) irTail {
	var model irTail
	var rising bool
	for i := last; i >= irDecimation && i > last-irTailWindow; i-- {
		if irCrossing(samples, i, true) {
			model.end[0], rising = i, true
			break
		}
		if irCrossing(samples, i, false) {
			model.end[0] = i
			break
		}
	}
	for section := range irTailSections {
		begin := max(irDecimation, last-irTailWindow+section*irTailStride)
		source := begin
		for source < last && !irCrossing(samples, source, rising) {
			source++
		}
		if source >= last {
			continue
		}
		model.start[section] = source
		width := model.end[0] - source
		target := model.end[section]
		if section+1 < irTailSections {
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

func (m irTail) encode(head []float64, delay int) ([]byte, error) {
	var words [coefficientWordCount]float32
	timeOffsets := words[irTapCount : 2*irTapCount]
	for i := range timeOffsets {
		timeOffsets[i] = float32(irHeadFrames) / irPositionScale
	}
	count := 0
	for i, value := range head[:m.end[0]] {
		if value != 0 {
			if count == irTapCount {
				return nil, fmt.Errorf("impulse exceeds %d stored taps", irTapCount)
			}
			words[count] = float32(value)
			timeOffsets[count] = float32(i) / irPositionScale
			count++
		}
	}
	if count == 0 {
		return nil, fmt.Errorf("IR contains no encodable filter taps")
	}
	const tailOffset = 2 * irTapCount
	for i := range irTailSections {
		words[tailOffset+i] = float32(max(1, m.end[i]-irDecimation))
		words[tailOffset+irTailSections+i] = float32(m.start[i]) / irPositionScale
		words[tailOffset+2*irTailSections+i] = float32(m.gain[i])
	}
	words[len(words)-2] = float32(delay)
	words[len(words)-1] = 1
	result := make([]byte, coefficientBinarySize)
	for i, w := range words {
		if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {
			return nil, fmt.Errorf("IR coefficient %d is not finite", i)
		}
		binary.LittleEndian.PutUint32(result[i*coefficientWordBytes:], math.Float32bits(w))
	}
	return result, nil
}
