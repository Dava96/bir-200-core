package wav

import (
	"math"
	"testing"
)

func TestImpulseResponseNormalization(t *testing.T) {
	const size = 16384
	const firstBin = 34
	const endBin = 51
	const delay = 79
	const tolerance = 1e-9
	samples := make([]float64, 401)
	samples[0] = 0.25
	samples[delay] = -0.5
	var magnitude float64
	for bin := firstBin; bin < endBin; bin++ {
		phase := 2 * math.Pi * float64(bin*delay) / size
		magnitude += math.Hypot(0.25-0.5*math.Cos(phase), 0.5*math.Sin(phase))
	}
	scale := (endBin - firstBin) / magnitude
	if err := normalizeImpulseResponse(samples); err != nil {
		t.Fatal(err)
	}
	for i, got := range samples {
		var want float64
		switch i {
		case 0:
			want = 0.25 * scale
		case delay:
			want = -0.5 * scale
		}
		if math.Abs(got-want) > tolerance {
			t.Fatalf("normalized sample %d = %.12g, want %.12g", i, got, want)
		}
	}
}

func TestImpulseResponseNormalizationUndefined(t *testing.T) {
	for _, samples := range [][]float64{nil, {1}, make([]float64, 64), {math.NaN(), 1, 1, 1, 1, 1, 1, 1}} {
		if err := normalizeImpulseResponse(samples); err == nil {
			t.Errorf("expected an error for %d samples", len(samples))
		}
	}
}
