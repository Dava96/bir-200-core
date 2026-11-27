package ir

import (
	"fmt"
	"math"
	"slices"
)

const irResampleRadius = 1024

func resampleIR(samples []float64, sourceRate int) ([]float64, error) {
	if sourceRate != rate44100 && sourceRate != rate48000 && sourceRate != rate96000 {
		return nil, fmt.Errorf("unsupported IR sample rate %d", sourceRate)
	}
	samples = samples[:min(len(samples), sourceRate/impulseWindowsPerSecond)]
	if sourceRate == irModelRate {
		return slices.Clone(samples), nil
	}

	ratio := float64(sourceRate) / irModelRate
	size := int(math.Round(float64(irModelRate) / float64(sourceRate) * float64(len(samples))))
	out := make([]float64, size)
	divisor, remainder := irModelRate, sourceRate
	for remainder != 0 {
		divisor, remainder = remainder, divisor%remainder
	}
	period := irModelRate / divisor
	kernels := make([][]float64, min(period, size))
	for i := range out {
		position := float64(i) * float64(sourceRate) / irModelRate
		center := int(math.Round(position))
		phase := i % period
		if kernels[phase] == nil {
			kernel := make([]float64, 2*irResampleRadius+1)
			for j := range kernel {
				x := (float64(center+j-irResampleRadius) - position) * irModelPi
				kernel[j] = 1
				if x != 0 {
					kernel[j] = math.Sin(x) / x
				}
			}
			kernels[phase] = kernel
		}

		begin := max(0, center-irResampleRadius)
		end := min(len(samples), center+irResampleRadius+1)
		weights := kernels[phase][begin-center+irResampleRadius:]
		var sum float64
		for j, v := range samples[begin:end] {
			sum += v * weights[j]
		}
		out[i] = sum * ratio
	}
	return out, nil
}
