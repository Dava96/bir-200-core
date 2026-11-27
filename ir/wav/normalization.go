package wav

import (
	"fmt"
	"math"
	"math/bits"
	"math/cmplx"
	"sync"
)

const (
	fftRadix    = 2
	fftPadding  = 35
	bandLowHz   = 200
	bandHighHz  = 300
	fftFullTurn = 6.283185307
)

type fftWorkspace struct {
	packed, roots []complex128
}

var fftWorkspaces [bits.UintSize]sync.Pool

func normalizationWorkspace(size int) (*fftWorkspace, *sync.Pool) {
	pool := &fftWorkspaces[bits.TrailingZeros(uint(size))]
	if workspace, ok := pool.Get().(*fftWorkspace); ok {
		return workspace, pool
	}
	return &fftWorkspace{packed: make([]complex128, size/fftRadix), roots: fftRoots(size)}, pool
}

func normalizeImpulseResponse(samples []float64) error {
	if len(samples) == 0 {
		return fmt.Errorf("cannot normalize an empty impulse response")
	}
	size := 1 << bits.Len(uint(len(samples)*fftPadding-1))
	low := (size*bandLowHz + modelRate/fftRadix) / modelRate
	high := (size*bandHighHz + modelRate/fftRadix) / modelRate
	if low >= high {
		return fmt.Errorf("impulse response too short to measure the %d–%d Hz normalization band", bandLowHz, bandHighHz)
	}

	workspace, pool := normalizationWorkspace(size)
	defer pool.Put(workspace)
	packed, roots := workspace.packed, workspace.roots
	packRealSamples(packed, samples)
	transformImpulseResponse(packed, roots, false)

	gain, err := normalizationGain(packed, roots, low, high)
	if err != nil {
		return err
	}
	scaleSpectrum(packed, roots, gain)
	transformImpulseResponse(packed, roots, true)
	unpackRealSamples(packed, samples)
	return nil
}

func splitImpulseResponseBin(packed, roots []complex128, bin int) (complex128, complex128) {
	a, b := packed[bin], cmplx.Conj(packed[len(packed)-bin])
	even := (a + b) / fftRadix
	odd := (a - b) / complex(0, fftRadix)
	rotated := roots[bin] * odd
	return even + rotated, even - rotated
}

func transformImpulseResponse(packed, roots []complex128, inverse bool) {
	size := len(packed)
	const rootBatch = 256
	var batch [rootBatch]complex128
	for half := size / fftRadix; half > 0; half /= fftRadix {
		stride := size / half
		for first := 0; first < half; first += rootBatch {
			twiddles := batch[:min(rootBatch, half-first)]
			gatherButterflyRoots(twiddles, roots, first, stride, inverse)
			for base := first; base < size; base += fftRadix * half {
				applyButterflies(packed[base:base+len(twiddles)], packed[base+half:base+half+len(twiddles)], twiddles)
			}
		}
	}
	reorderBitReversedBins(packed)
}

func gatherButterflyRoots(batch, roots []complex128, first, stride int, inverse bool) {
	for j := range batch {
		root := roots[(first+j)*stride]
		if inverse {
			root = cmplx.Conj(root)
		}
		batch[j] = root
	}
}

func packRealSamples(packed []complex128, samples []float64) {
	clear(packed[(len(samples)+1)/fftRadix:])
	for i := 0; i < len(samples); i += fftRadix {
		var odd float64
		if i+1 < len(samples) {
			odd = samples[i+1]
		}
		packed[i/fftRadix] = complex(samples[i], odd)
	}
}

func fftRoots(size int) []complex128 {
	roots := make([]complex128, size/fftRadix)
	for i := range roots {
		sin, cos := math.Sincos(-float64(i) * fftFullTurn / float64(size))
		roots[i] = complex(cos, sin)
	}
	return roots
}

func normalizationGain(packed, roots []complex128, low, high int) (float64, error) {
	var magnitude float64
	for bin := low; bin < high; bin++ {
		positive, _ := splitImpulseResponseBin(packed, roots, bin)
		magnitude += cmplx.Abs(positive)
	}
	gain := float64(high-low) / magnitude
	if math.IsInf(gain, 0) || math.IsNaN(gain) || gain == 0 {
		return 0, fmt.Errorf("cannot normalize impulse response from its %d–%d Hz response", bandLowHz, bandHighHz)
	}

	return gain, nil
}

func scaleSpectrum(packed, roots []complex128, gain float64) {
	dc := real(packed[0]) + imag(packed[0])
	nyquist := real(packed[0]) - imag(packed[0])
	dc *= gain
	nyquist *= gain
	packed[0] = complex((dc+nyquist)/fftRadix, (dc-nyquist)/fftRadix)
	middle := len(packed) / fftRadix
	packed[middle] *= complex(gain, 0)
	for bin := 1; bin < middle; bin++ {
		positive, mirrored := splitImpulseResponseBin(packed, roots, bin)
		positive *= complex(gain, 0)
		mirrored *= complex(gain, 0)
		even := (positive + mirrored) / fftRadix
		odd := cmplx.Conj(roots[bin]) * ((positive - mirrored) / fftRadix)
		packed[bin] = even + 1i*odd
		packed[len(packed)-bin] = cmplx.Conj(even) + 1i*cmplx.Conj(odd)
	}
}

func unpackRealSamples(packed []complex128, samples []float64) {
	divisor := float64(len(packed))
	for i := 0; i < len(samples); i += fftRadix {
		bin := packed[i/fftRadix]
		samples[i] = real(bin) / divisor
		if i+1 < len(samples) {
			samples[i+1] = imag(bin) / divisor
		}
	}
}

func reorderBitReversedBins(packed []complex128) {
	size := len(packed)
	shift := bits.UintSize - bits.TrailingZeros(uint(size))
	for i := range packed {
		j := int(bits.Reverse(uint(i)) >> shift)
		if i < j {
			packed[i], packed[j] = packed[j], packed[i]
		}
	}
}

func applyButterflies(left, right, roots []complex128) {
	for j, root := range roots {
		a, b := left[j], right[j]
		left[j] = a + b
		right[j] = (a - b) * root
	}
}
