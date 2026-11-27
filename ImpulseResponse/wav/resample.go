package wav

import (
	"fmt"
	"math"
)

const resampleRadius = 1024

func resampleImpulseResponse(samples []float64, sourceRate int) ([]float64, error) {
	if sourceRate != rate44100 && sourceRate != rate48000 && sourceRate != rate96000 {
		return nil, fmt.Errorf("unsupported impulse response sample rate %d", sourceRate)
	}
	samples = samples[:min(len(samples), sourceRate/impulseWindowsPerSecond)]
	if sourceRate == modelRate {
		return samples, nil
	}

	ratio := float64(sourceRate) / modelRate
	size := int(math.Round(float64(modelRate) / float64(sourceRate) * float64(len(samples))))
	period := resamplingPhaseCount(sourceRate)
	return interpolateSamples(samples, sourceRate, size, period, ratio), nil
}

func interpolateSamples(samples []float64, sourceRate, size, period int, ratio float64) []float64 {
	out := make([]float64, size)
	kernel := make([]float64, 2*resampleRadius+1)
	for phase := range min(period, size) {
		firstPosition := float64(phase) * float64(sourceRate) / modelRate
		fillInterpolationKernel(kernel, int(math.Round(firstPosition)), firstPosition)
		for i := phase; i < size; i += period {
			position := float64(i) * float64(sourceRate) / modelRate
			out[i] = convolveAt(samples, int(math.Round(position)), kernel) * ratio
		}
	}
	return out
}

func resamplingPhaseCount(sourceRate int) int {
	divisor, remainder := modelRate, sourceRate
	for remainder != 0 {
		divisor, remainder = remainder, divisor%remainder
	}
	return modelRate / divisor
}

func fillInterpolationKernel(kernel []float64, center int, position float64) {
	for j := range kernel {
		x := (float64(center+j-resampleRadius) - position) * modelPi
		kernel[j] = 1
		if x != 0 {
			kernel[j] = math.Sin(x) / x
		}
	}
}

func convolveAt(samples []float64, center int, kernel []float64) float64 {
	begin := max(0, center-resampleRadius)
	end := min(len(samples), center+resampleRadius+1)
	weights := kernel[begin-center+resampleRadius:]
	return weightedSampleSum(samples[begin:end], weights)
}
