package wav

import (
	"fmt"
	"math"
	"slices"
)

const resampleRadius = 1024

func resampleImpulseResponse(samples []float64, sourceRate int) ([]float64, error) {
	if sourceRate != rate44100 && sourceRate != rate48000 && sourceRate != rate96000 {
		return nil, fmt.Errorf("unsupported impulse response sample rate %d", sourceRate)
	}
	samples = samples[:min(len(samples), sourceRate/impulseWindowsPerSecond)]
	if sourceRate == modelRate {
		return slices.Clone(samples), nil
	}

	ratio := float64(sourceRate) / modelRate
	size := int(math.Round(float64(modelRate) / float64(sourceRate) * float64(len(samples))))
	period := resamplingPhaseCount(sourceRate)
	return interpolateSamples(samples, sourceRate, size, period, ratio), nil
}

func interpolateSamples(samples []float64, sourceRate, size, period int, ratio float64) []float64 {
	out := make([]float64, size)
	kernels := make([][]float64, min(period, size))
	for i := range out {
		position := float64(i) * float64(sourceRate) / modelRate
		center := int(math.Round(position))
		phase := i % period
		if kernels[phase] == nil {
			kernels[phase] = interpolationKernel(center, position)
		}

		sum := convolveAt(samples, center, kernels[phase])
		out[i] = sum * ratio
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

func interpolationKernel(center int, position float64) []float64 {
	kernel := make([]float64, 2*resampleRadius+1)
	for j := range kernel {
		x := (float64(center+j-resampleRadius) - position) * modelPi
		kernel[j] = 1
		if x != 0 {
			kernel[j] = math.Sin(x) / x
		}
	}
	return kernel
}

func convolveAt(samples []float64, center int, kernel []float64) float64 {
	begin := max(0, center-resampleRadius)
	end := min(len(samples), center+resampleRadius+1)
	weights := kernel[begin-center+resampleRadius:]
	return weightedSampleSum(samples[begin:end], weights)
}
