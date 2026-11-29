package response

import (
	"context"
	"math"
	"math/cmplx"
	"slices"
)

const (
	decibelBase       = 10
	twoSided          = 2
	minLevelDBFS      = -300
	amplitudeDecibels = 20
)

type spectralBin struct {
	level, spread float64
}

func (plan *fftPlan) spectra(ctx context.Context, samples []float64, bins []int, settle, windows int, phases []complex128) ([]spectralBin, error) {
	values := make([]float64, len(bins)*windows)
	spectrum := plan.scratch
	period := len(spectrum)
	for window := range windows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		start := settle + window*period
		for i, sample := range samples[start : start+period] {
			spectrum[i] = complex(sample, 0)
		}
		plan.transform()
		for i, bin := range bins {
			amplitude := cmplx.Abs(spectrum[bin])
			if phases != nil && amplitude > 0 {
				phases[i*windows+window] = spectrum[bin] / complex(amplitude, 0)
			}
			magnitude := twoSided * amplitude / float64(period)
			values[i*windows+window] = max(minLevelDBFS, amplitudeDecibels*math.Log10(magnitude))
		}
	}
	result := make([]spectralBin, len(bins))
	for i := range result {
		sorted := values[i*windows : (i+1)*windows]
		slices.Sort(sorted)
		median := (sorted[windows/twoSided] + sorted[(windows-1)/twoSided]) / twoSided
		result[i] = spectralBin{median, sorted[windows-1] - sorted[0]}
	}
	return result, nil
}

type fftPlan struct {
	scratch   []complex128
	rotations []complex128
}

func newFFTPlan(period int, cacheRotations bool) fftPlan {
	plan := fftPlan{scratch: make([]complex128, period)}
	if cacheRotations {
		plan.rotations = make([]complex128, period/twoSided)
		for column := range plan.rotations {
			plan.rotations[column] = cmplx.Rect(1, -twoSided*math.Pi*float64(column)/float64(period))
		}
	}
	return plan
}

func (plan *fftPlan) transform() {
	samples := plan.scratch
	if plan.rotations == nil {
		fft(samples)
		return
	}
	reorderByReversedBits(samples)
	for size := twoSided; size <= len(samples); size *= twoSided {
		half := size / twoSided
		stride := len(samples) / size
		for start := 0; start < len(samples); start += size {
			block := samples[start : start+size]
			even, odd := block[:half], block[half:]
			for column := range even {
				value := odd[column] * plan.rotations[column*stride]
				original := even[column]
				even[column], odd[column] = original+value, original-value
			}
		}
	}
}

func fft(samples []complex128) {
	reorderByReversedBits(samples)
	for size := twoSided; size <= len(samples); size *= twoSided {
		applyFFTStage(samples, size)
	}
}

func reorderByReversedBits(samples []complex128) {
	for i, reversed := 1, 0; i < len(samples); i++ {
		reversed = nextReversedIndex(reversed, len(samples)>>1)
		if i < reversed {
			samples[i], samples[reversed] = samples[reversed], samples[i]
		}
	}
}

func nextReversedIndex(reversed, bit int) int {
	for ; reversed&bit != 0; bit >>= 1 {
		reversed ^= bit
	}
	return reversed ^ bit
}

func applyFFTStage(samples []complex128, size int) {
	half := size / twoSided
	for column := range half {
		rotation := cmplx.Rect(1, -twoSided*math.Pi*float64(column)/float64(size))
		applyButterflies(samples, size, half, column, rotation)
	}
}

func applyButterflies(samples []complex128, size, half, column int, rotation complex128) {
	for i := column; i < len(samples); i += size {
		odd := samples[i+half] * rotation
		even := samples[i]
		samples[i], samples[i+half] = even+odd, even-odd
	}
}
