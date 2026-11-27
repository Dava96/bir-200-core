package wav

import (
	"encoding/binary"
	"math"
	"math/cmplx"
	"testing"
)

type responseTap struct {
	frame int
	gain  float64
}

// TestConversionToneResponse compares the steady-state gain and phase of every
// integer-frequency tone from 1 Hz to 20 kHz. This short synthetic IR keeps
// its significant energy in the stored taps. Tail playback requires the pedal.
func TestConversionToneResponse(t *testing.T) {
	const (
		onset            = 24
		framesAfterOnset = 512
		lastToneHz       = 20000
		referenceRate    = 96000
		maxResponseError = 0.00005
	)
	source := []responseTap{
		{onset, 0.75},
		{onset + 46, -0.25},
		{onset + 176, 0.125},
		{onset + 316, 0.0625},
		// This quiet opposite-polarity tap gives the tail model a zero crossing.
		{onset + 318, -0.00001},
	}
	samples := make([]byte, (onset+framesAfterOnset)*CoefficientWordBytes)
	for _, tap := range source {
		offset := tap.frame * CoefficientWordBytes
		binary.LittleEndian.PutUint32(samples[offset:], math.Float32bits(float32(tap.gain)))
	}
	raw, err := Convert(waveFixture(wavFloat, floatBits, monoChannels, referenceRate, samples), 0)
	if err != nil {
		t.Fatal(err)
	}
	taps := decodeResponseTaps(t, raw)
	gain := referenceNormalizationGain(source)
	var worstHz int
	var worstError float64
	for hz := 1; hz <= lastToneHz; hz++ {
		frequency := float64(hz) / referenceRate
		want := complex(gain, 0) * toneResponse(source, frequency)
		got := toneResponse(taps, frequency)
		if delta := cmplx.Abs(got - want); delta > worstError {
			worstError, worstHz = delta, hz
		}
	}
	if worstError > maxResponseError {
		t.Fatalf("tone response differs by %.6g at %d Hz (limit %.6g)", worstError, worstHz, maxResponseError)
	}
	t.Logf("maximum complex gain error %.6g at %d Hz", worstError, worstHz)
}

func decodeResponseTaps(t *testing.T, raw []byte) []responseTap {
	t.Helper()
	const (
		storedTaps    = 1640
		wordCount     = 3354
		positionScale = 16384
	)
	if len(raw) != wordCount*CoefficientWordBytes {
		t.Fatalf("got %d coefficient bytes", len(raw))
	}
	word := func(index int) float64 {
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(raw[index*CoefficientWordBytes:])))
	}
	delay := word(wordCount - 2)
	if delay < 0 || math.IsNaN(delay) || math.IsInf(delay, 0) || delay != math.Trunc(delay) {
		t.Fatalf("invalid onset delay %v", delay)
	}
	var taps []responseTap
	for index := range storedTaps {
		gain := word(index)
		if gain == 0 {
			continue
		}
		position := word(storedTaps+index) * positionScale
		if math.IsNaN(gain) || math.IsInf(gain, 0) || position < 0 || position > positionScale || position != math.Trunc(position) {
			t.Fatalf("invalid stored tap %d at %v with gain %v", index, position, gain)
		}
		taps = append(taps, responseTap{int(delay + position), gain})
	}
	return taps
}

func referenceNormalizationGain(source []responseTap) float64 {
	const (
		// This 512-frame fixture uses the 32768-point normalization grid.
		fftSize  = 32768
		firstBin = 68
		endBin   = 102
	)
	var sum float64
	for bin := firstBin; bin < endBin; bin++ {
		sum += cmplx.Abs(toneResponse(source, float64(bin)/fftSize))
	}
	return (endBin - firstBin) / sum
}

func toneResponse(taps []responseTap, cyclesPerSample float64) complex128 {
	var sum complex128
	for _, tap := range taps {
		sin, cos := math.Sincos(-2 * math.Pi * cyclesPerSample * float64(tap.frame))
		sum += complex(tap.gain*cos, tap.gain*sin)
	}
	return sum
}
