package response

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestStereoRouteNormalization(t *testing.T) {
	stimulus, err := Multisine(IR200SampleRate, 1024, []int{7, 25, 80}, 0.15)
	if err != nil {
		t.Fatal(err)
	}
	const routeDelay = 3
	const effectDelay = 5
	const effectGain = 0.5
	run := func(aGain float64, aDelay int) Result {
		t.Helper()
		take := 0
		audio := loopback(func(request CaptureRequest) (Capture, error) {
			channels := [][]float64{make([]float64, request.Frames), make([]float64, request.Frames)}
			if !request.Silent {
				take++
				for i := range request.Frames {
					n := len(request.Period)
					channels[0][i] = aGain * request.Period[(i+n-take-aDelay)%n]
					channels[1][i] = request.Period[(i+n-take)%n]
				}
			}
			return Capture{request.SampleRate, channels}, nil
		})
		result, err := Measure(t.Context(), audio, stimulus, Options{Repeat: true})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	raw := run(effectGain*0.8, routeDelay+effectDelay)
	ref := run(0.8, routeDelay)
	normalized := raw.Stereo.Relative(ref.Stereo)
	if len(normalized) != len(stimulus.bins) {
		t.Fatalf("stereo bins = %d, want %d", len(normalized), len(stimulus.bins))
	}
	for i, point := range normalized {
		ratio, ok := point.Complex()
		if !ok {
			t.Fatalf("bin rejected: %#v", point)
		}
		phase := -2 * math.Pi * float64(effectDelay*stimulus.bins[i]) / float64(stimulus.period)
		want := cmplx.Rect(effectGain, phase)
		assertNear(t, real(ratio), real(want))
		assertNear(t, imag(ratio), imag(want))
		assertNear(t, point.GainDB, 20*math.Log10(effectGain))
		assertNear(t, point.PhaseDegrees, phaseDegrees(want))
	}
	referenceWithGap := ref.Stereo[1:]
	if got := raw.Stereo.Relative(referenceWithGap)[0].Flags; got != StereoReferenceUnusable {
		t.Fatalf("missing reference flags = %v", got)
	}
}

func TestStereoRejectsUnusableAndUnstablePhaseWithoutChangingMagnitude(t *testing.T) {
	stimulus, err := Multisine(IR200SampleRate, 1024, []int{27}, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	makeCapture := func(leftGain float64, delays [3]int) Capture {
		left, right := make([]float64, 4*stimulus.period), make([]float64, 4*stimulus.period)
		for window, delay := range delays {
			offset := (window + 1) * stimulus.period
			for i, sample := range stimulus.samples {
				left[offset+i] = leftGain * stimulus.samples[(i+stimulus.period-delay)%stimulus.period]
				right[offset+i] = sample
			}
		}
		return Capture{stimulus.rate, [][]float64{left, right}}
	}
	silent := Capture{stimulus.rate, [][]float64{make([]float64, 4*stimulus.period), make([]float64, 4*stimulus.period)}}
	through := makeCapture(1, [3]int{})
	shifted := makeCapture(1, [3]int{1, 1, 1})
	for _, trial := range []struct {
		signal         Capture
		repeat         *Capture
		want           StereoFlags
		allowMagnitude bool
	}{
		{makeCapture(0, [3]int{}), nil, StereoChannelAUnusable, false},
		{makeCapture(1, [3]int{0, 1, 2}), nil, StereoPhaseUnstable, true},
		{through, &shifted, StereoPhaseRepeatMismatch, true},
	} {
		result, err := Analyze(stimulus, trial.signal, silent, trial.repeat, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if point := result.Stereo[0]; point.Flags != trial.want {
			t.Fatalf("flags = %v, want %v", point.Flags, trial.want)
		}
		if got := result.Channels[0].Curve()[0].Usable; got != trial.allowMagnitude {
			t.Fatalf("magnitude usability = %v, want %v", got, trial.allowMagnitude)
		}
	}
}

func TestCompareStereoWrapsPhaseDifference(t *testing.T) {
	predicted := StereoCurve{{Hz: 1000, GainDB: 1, PhaseDegrees: -179}}
	measured := StereoCurve{{Hz: 1000, PhaseDegrees: 179}}
	result, err := CompareStereo(predicted, measured, 80, 8000, 1)
	if err != nil || result != (StereoComparison{Bins: 1, P95GainErrorDB: 1, P95PhaseErrorDegrees: 2}) {
		t.Fatalf("comparison = %#v, %v", result, err)
	}
}
