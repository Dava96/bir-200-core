package ir

import (
	"fmt"
	"math"
	"math/bits"
	"math/cmplx"
)

const (
	irFFTRadix    = 2
	irFFTPadding  = 35
	irBandLowHz   = 200
	irBandHighHz  = 300
	irFFTFullTurn = 6.283185307
)

func normalizeIR(samples []float64) error {
	if len(samples) == 0 {
		return fmt.Errorf("cannot normalize an empty IR")
	}
	size := 1 << bits.Len(uint(len(samples)*irFFTPadding-1))
	low := (size*irBandLowHz + irModelRate/irFFTRadix) / irModelRate
	high := (size*irBandHighHz + irModelRate/irFFTRadix) / irModelRate
	if low >= high {
		return fmt.Errorf("IR too short to measure the %d–%d Hz normalization band", irBandLowHz, irBandHighHz)
	}

	packed := make([]complex128, size/irFFTRadix)
	for i := 0; i < len(samples); i += irFFTRadix {
		var odd float64
		if i+1 < len(samples) {
			odd = samples[i+1]
		}
		packed[i/irFFTRadix] = complex(samples[i], odd)
	}
	roots := make([]complex128, len(packed))
	for i := range roots {
		sin, cos := math.Sincos(-float64(i) * irFFTFullTurn / float64(size))
		roots[i] = complex(cos, sin)
	}
	transformIR(packed, roots, false)

	var magnitude float64
	for bin := low; bin < high; bin++ {
		positive, _ := splitIRBin(packed, roots, bin)
		magnitude += cmplx.Abs(positive)
	}
	gain := float64(high-low) / magnitude
	if math.IsInf(gain, 0) || math.IsNaN(gain) || gain == 0 {
		return fmt.Errorf("cannot normalize IR from its %d–%d Hz response", irBandLowHz, irBandHighHz)
	}

	dc := real(packed[0]) + imag(packed[0])
	nyquist := real(packed[0]) - imag(packed[0])
	dc *= gain
	nyquist *= gain
	packed[0] = complex((dc+nyquist)/irFFTRadix, (dc-nyquist)/irFFTRadix)
	middle := len(packed) / irFFTRadix
	packed[middle] *= complex(gain, 0)
	for bin := 1; bin < middle; bin++ {
		positive, mirrored := splitIRBin(packed, roots, bin)
		positive *= complex(gain, 0)
		mirrored *= complex(gain, 0)
		even := (positive + mirrored) / irFFTRadix
		odd := cmplx.Conj(roots[bin]) * ((positive - mirrored) / irFFTRadix)
		packed[bin] = even + 1i*odd
		packed[len(packed)-bin] = cmplx.Conj(even) + 1i*cmplx.Conj(odd)
	}
	transformIR(packed, roots, true)
	divisor := float64(len(packed))
	for i := 0; i < len(samples); i += irFFTRadix {
		bin := packed[i/irFFTRadix]
		samples[i] = real(bin) / divisor
		if i+1 < len(samples) {
			samples[i+1] = imag(bin) / divisor
		}
	}
	return nil
}

func splitIRBin(packed, roots []complex128, bin int) (complex128, complex128) {
	a, b := packed[bin], cmplx.Conj(packed[len(packed)-bin])
	even := (a + b) / irFFTRadix
	odd := (a - b) / complex(0, irFFTRadix)
	rotated := roots[bin] * odd
	return even + rotated, even - rotated
}

func transformIR(packed, roots []complex128, inverse bool) {
	size := len(packed)
	for half := size / irFFTRadix; half > 0; half /= irFFTRadix {
		stride := size / half
		for base := 0; base < size; base += irFFTRadix * half {
			for j := range half {
				root := roots[j*stride]
				if inverse {
					root = cmplx.Conj(root)
				}
				a, b := packed[base+j], packed[base+j+half]
				packed[base+j] = a + b
				packed[base+j+half] = (a - b) * root
			}
		}
	}
	shift := bits.UintSize - bits.TrailingZeros(uint(size))
	for i := range packed {
		j := int(bits.Reverse(uint(i)) >> shift)
		if i < j {
			packed[i], packed[j] = packed[j], packed[i]
		}
	}
}
