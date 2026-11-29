package response

import (
	"math"
	"slices"
	"testing"
)

func TestStimulusPresetsAndPCM(t *testing.T) {
	broad, err := Broadband(0.024)
	if err != nil {
		t.Fatal(err)
	}
	dense, err := DenseBroadband(0.024)
	if err != nil {
		t.Fatal(err)
	}
	focused, err := FocusedBass(0.024)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		stimulus    Stimulus
		count       int
		first, last float64
	}{
		{broad, 103, 26.91650390625, 15999.169921875},
		{dense, 452, 21.533203125, 19998.96240234375},
		{focused, 30, 20.1873779296875, 39.70184326171875},
	} {
		rate, wave := test.stimulus.Waveform()
		frequencies := test.stimulus.Frequencies()
		if len(frequencies) != test.count {
			t.Fatalf("got %d frequencies, want %d", len(frequencies), test.count)
		}
		assertNear(t, frequencies[0], test.first)
		assertNear(t, frequencies[len(frequencies)-1], test.last)
		assertNear(t, math.Abs(slices.MaxFunc(wave, compareMagnitude)), 0.024)
		replay, err := FromPCM(rate, wave, test.stimulus.bins)
		if err != nil {
			t.Fatal(err)
		}
		wave[0] = 1
		if !slices.Equal(replay.samples, test.stimulus.samples) {
			t.Fatal("PCM import must retain its own waveform")
		}
	}
}

func compareMagnitude(a, b float64) int {
	switch {
	case math.Abs(a) < math.Abs(b):
		return -1
	case math.Abs(a) > math.Abs(b):
		return 1
	default:
		return 0
	}
}

func TestCurveComparisonAndCalibration(t *testing.T) {
	base := Curve{{100, 1, true}, {400, 5, true}, {800, 0, false}, {1600, 8, true}}
	value, valid := base.At(200)
	if !valid {
		t.Fatal("missing interior point")
	}
	assertNear(t, value, 3)
	for _, hz := range []float64{50, 600, 800, 1000, 2000} {
		if _, valid := base.At(hz); valid {
			t.Fatalf("invented gain at %g Hz", hz)
		}
	}
	ref := Curve{{100, 2, true}, {400, 2, true}}
	predicted := base.Cascade(ref)
	cmp, err := Compare(predicted, base, 80, 8000, 2)
	if err != nil || cmp != (Comparison{2, 2, 2, 0}) {
		t.Fatalf("comparison = %#v, %v", cmp, err)
	}
	relative := predicted.Relative(ref)
	assertNear(t, relative[0].DB, base[0].DB)
	if relative[2].Usable || relative[3].Usable {
		t.Fatal("relative response extended beyond qualified overlap")
	}
	corners := [2][2]Curve{{{{100, 0, true}}, {{100, 2, true}}}, {{{100, 4, true}}, {{100, 6, true}}}}
	interpolated, err := Bilinear(corners, 0.5, 0.25)
	if err != nil || !interpolated[0].Usable {
		t.Fatalf("interpolation = %#v, %v", interpolated, err)
	}
	assertNear(t, interpolated[0].DB, 2)
	corners[1][1][0].Usable = false
	interpolated, err = Bilinear(corners, 0.5, 0.25)
	if err != nil || interpolated[0].Usable {
		t.Fatalf("used unqualified calibration corner = %#v, %v", interpolated, err)
	}
}

func TestCombinedCurvesPreserveGapsOnDifferentGrids(t *testing.T) {
	base := Curve{{100, 10, true}, {400, 10, true}}
	detailed := Curve{{75, 0, true}, {100, 2, true}, {150, 4, true}, {200, 0, false}, {300, 6, true}, {400, 8, true}, {500, 10, true}}
	calibrated, err := Bilinear([2][2]Curve{{base, detailed}}, 0.5, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name  string
		curve Curve
		at150 float64
	}{
		{"relative", base.Relative(detailed), 6},
		{"cascade", base.Cascade(detailed), 14},
		{"bilinear", calibrated, 7},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, hz := range []float64{75, 175, 200, 250, 500} {
				if _, ok := test.curve.At(hz); ok {
					t.Errorf("%g Hz should be unusable", hz)
				}
			}
			value, ok := test.curve.At(150)
			if !ok {
				t.Fatal("lost the usable point at 150 Hz")
			}
			assertNear(t, value, test.at150)
			measured := Curve{{150, 0, true}, {200, 0, true}, {300, 0, true}}
			if comparison, err := Compare(test.curve, measured, 100, 400, 3); err == nil || comparison.Bins != 2 {
				t.Fatalf("comparison = %#v, %v, want insufficient overlap with two usable bins", comparison, err)
			}
		})
	}
}
