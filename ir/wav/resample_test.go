package wav

import (
	"math"
	"slices"
	"testing"
)

func TestResampleMatchesLoader(t *testing.T) {
	samples := []float64{0.75, -0.5, 0.25, 0, 0.1, 0.375, -0.125, 0, -0.25}
	for _, tc := range []struct {
		rate int
		want []float64
	}{
		{44100, []float64{0.34453125, 0.09508222456646345, -0.2011930738179584, -0.2163008454808098, 0.02788978691538887, 0.201045161452766, 0.1074594359999084, -0.07738632533516117, -0.07818996907982791, 0.1058711556190366, 0.2312385703440366, 0.1553019128875859, -0.00136661551686862, -0.05834362633768982, -0.01232229660086037, 0.008181855321694296, -0.05078672961833264, -0.1110838411112239, -0.09588689242349455, -0.03096065371774875}},
		{48000, []float64{0.3749999999999999, 0.07068959810055621, -0.2499999999999998, -0.1803833753060086, 0.1249999999999997, 0.2065569348006505, 4.188484983325747e-16, -0.11721887872165, 0.04999999999999964, 0.2410060566820132, 0.1875000000000007, 0.002296608125424184, -0.0625000000000005, -0.005010845605348573, 4.189326399908145e-16, -0.08238110008060019, -0.1250000000000006, -0.07027600080014043}},
		{96000, samples},
	} {
		got, err := resampleImpulseResponse(samples, tc.rate)
		if err != nil || len(got) != len(tc.want) {
			t.Fatalf("%d Hz: got %d frames, want %d, err %v", tc.rate, len(got), len(tc.want), err)
		}
		for j, want := range tc.want {
			if math.Abs(got[j]-want) > 1e-14 {
				t.Errorf("%d Hz frame %d: got %.16g, want %.16g", tc.rate, j, got[j], want)
			}
		}
	}
}

func TestResampleCapsSourceWindow(t *testing.T) {
	for _, rate := range []int{44100, 48000, 96000} {
		source := make([]float64, rate/impulseWindowsPerSecond+1)
		source[len(source)-1] = 1
		got, err := resampleImpulseResponse(source, rate)
		if err != nil || len(got) != 48000 || slices.Max(got) != 0 || slices.Min(got) != 0 {
			t.Fatalf("%d Hz: unexpected output for out-of-window impulse (%d samples, err %v)", rate, len(got), err)
		}
	}
}
