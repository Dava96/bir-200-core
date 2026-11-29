package response

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
)

type loopback func(CaptureRequest) (Capture, error)

func (loop loopback) Capture(_ context.Context, request CaptureRequest) (Capture, error) {
	return loop(request)
}

func TestMeasureKnownStereoResponse(t *testing.T) {
	stimulus, err := Multisine(IR200SampleRate, 1024, []int{7, 25, 80}, 0.15)
	if err != nil {
		t.Fatal(err)
	}
	options := Options{SettlingFrames: 410, Repeat: true}
	var calls []bool
	var buffers [][]float64
	transport := loopback(func(request CaptureRequest) (Capture, error) {
		calls = append(calls, request.Silent)
		if buffers == nil {
			buffers = [][]float64{make([]float64, request.Frames), make([]float64, request.Frames)}
		}
		for i := range request.Frames {
			input := request.Period[(i+len(request.Period)-3)%len(request.Period)]
			left := 0.4 * input
			right := 0.6 * (input + 0.5*request.Period[(i+len(request.Period)-4)%len(request.Period)])
			if request.Silent {
				left, right = 0, 0
			}
			buffers[0][i], buffers[1][i] = left, right
		}
		return Capture{request.SampleRate, buffers}, nil
	})
	result, err := Measure(t.Context(), transport, stimulus, options)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(calls, []bool{true, false, false}) || len(result.Channels) != 2 {
		t.Fatalf("capture order %v, channels %d", calls, len(result.Channels))
	}
	for i, hz := range stimulus.Frequencies() {
		left, right := result.Channels[0].Points[i], result.Channels[1].Points[i]
		if left.Reading.Flags != 0 || right.Reading.Flags != 0 {
			t.Fatalf("unexpected rejection at %g Hz: left %#v, right %#v", hz, left, right)
		}
		assertNear(t, left.GainDB, 20*math.Log10(0.4))
		phase := 2 * math.Pi * hz / IR200SampleRate
		assertNear(t, right.GainDB, 20*math.Log10(0.6*math.Sqrt(1.25+math.Cos(phase))))
	}
}

func TestAnalyzeQualifications(t *testing.T) {
	stimulus, err := Multisine(IR200SampleRate, 4096, []int{2}, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	makeCapture := func(gains ...float64) Capture {
		data := make([]float64, stimulus.period*len(gains))
		for window, gain := range gains {
			for i, sample := range stimulus.samples {
				data[window*stimulus.period+i] = sample * gain
			}
		}
		return Capture{stimulus.rate, [][]float64{data}}
	}
	quiet := makeCapture(0, 0, 0, 0)
	below := makeCapture(0, 1e-5, 1e-5, 1e-5)
	unsteady := makeCapture(0, 1e-3, 1e-3, 2e-3)
	normal := makeCapture(0, 1e-3, 1e-3, 1e-3)
	clipped := makeCapture(5, 1e-3, 1e-3, 1e-3)
	for _, test := range []struct {
		name          string
		signal, noise Capture
		repeat        *Capture
		extended      bool
		flags         Flags
		admitted      bool
	}{
		{"floor", below, quiet, nil, false, BelowFloor, false},
		{"noise", normal, normal, nil, false, BelowNoise, false},
		{"unstable", unsteady, quiet, nil, false, Unstable, false},
		{"clipping in settling frames", clipped, quiet, nil, false, Clipped, false},
		{"repeat unstable", normal, quiet, &unsteady, false, UnqualifiedRepeat, false},
		{"repeat disagrees", normal, quiet, &below, false, RepeatMismatch | UnqualifiedRepeat, false},
		{"repeat extends bass floor", below, quiet, &below, true, 0, true},
		{"repeat floor with insufficient noise margin", below, below, &below, true, BelowFloor | BelowNoise | UnqualifiedRepeat, false},
		{"clipped repeat", normal, quiet, &clipped, false, Clipped, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := Analyze(stimulus, test.signal, test.noise, test.repeat, Options{Extended: test.extended})
			if err != nil {
				t.Fatal(err)
			}
			got := result.Channels[0].Points[0].Reading
			if got.Flags != test.flags || got.Extended != test.admitted {
				t.Fatalf("reading = %#v, want flags %v, extended %v", got, test.flags, test.admitted)
			}
		})
	}
}

func TestCaptureFramesForExtendedOfflineAnalysis(t *testing.T) {
	const period = 8192
	stimulus, err := Sine(IR200SampleRate, period, 32, 0.1)
	if err != nil {
		t.Fatal(err)
	}
	options := Options{SettlingFrames: 117, Windows: 2, Extended: true}
	frames, err := stimulus.CaptureFrames(options)
	if want := options.SettlingFrames + period*options.Windows; err != nil || frames != want {
		t.Fatalf("capture frames = %d, %v, want %d", frames, err, want)
	}
	rate, waveform := stimulus.Waveform()
	makeTake := func(gain float64) Capture {
		samples := make([]float64, frames)
		for i := range samples {
			samples[i] = gain * waveform[i%len(waveform)]
		}
		return Capture{rate, [][]float64{samples}}
	}
	signal, silence, repeat := makeTake(1e-5), makeTake(0), makeTake(1e-5)
	result, err := Analyze(stimulus, signal, silence, &repeat, options)
	if err != nil {
		t.Fatal(err)
	}
	if reading := result.Channels[0].Points[0].Reading; reading.Flags != 0 || !reading.Extended {
		t.Fatalf("reading = %#v, want usable extended reading", reading)
	}
	if _, err := Analyze(stimulus, signal, silence, nil, options); err == nil {
		t.Fatal("extended analysis accepted a missing repeat")
	}
}

func TestSineHarmonicRatio(t *testing.T) {
	stimulus, err := Sine(IR200SampleRate, 1024, 1000, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	transport := loopback(func(request CaptureRequest) (Capture, error) {
		channel := make([]float64, request.Frames)
		if !request.Silent {
			for i := range channel {
				theta := 2 * math.Pi * float64(stimulus.bins[0]) * float64(i%len(request.Period)) / float64(len(request.Period))
				channel[i] = 0.3*math.Sin(theta) + 0.03*math.Sin(2*theta) + 0.012*math.Sin(3*theta)
			}
		}
		return Capture{request.SampleRate, [][]float64{channel}}, nil
	})
	results, err := MeasureSines(t.Context(), transport, stimulus.rate, stimulus.period, []float64{1000}, stimulus.peak, Options{})
	if err != nil {
		t.Fatal(err)
	}
	channel := results[0].Channels[0]
	if !channel.HarmonicRatioAvailable || channel.Harmonics[0].Order != 2 || channel.Harmonics[8].Order != 10 {
		t.Fatalf("harmonic analysis = %#v", channel)
	}
	assertNear(t, channel.HarmonicRatio, math.Hypot(0.1, 0.04))
	assertNear(t, channel.Points[0].GainDB+channel.Points[0].InputDBFS, 20*math.Log10(0.3))
}

func TestRejectBadCaptureAndCancelledContext(t *testing.T) {
	stimulus, err := Sine(IR200SampleRate, 1024, 1000, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	badCapture := loopback(func(request CaptureRequest) (Capture, error) {
		return Capture{request.SampleRate, [][]float64{{0}}}, nil
	})
	if _, err := Measure(t.Context(), badCapture, stimulus, Options{}); err == nil {
		t.Fatal("accepted short capture")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Measure(ctx, badCapture, stimulus, Options{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v, want cancelled context", err)
	}
}

type analysisCancelContext struct {
	context.Context
	cancel context.CancelFunc
	checks int
}

func (ctx *analysisCancelContext) Err() error {
	ctx.checks--
	if ctx.checks == 0 {
		ctx.cancel()
	}
	return ctx.Context.Err()
}

func TestRecordingAnalyzeStopsOnCancellation(t *testing.T) {
	stimulus, err := Sine(IR200SampleRate, 1024, 1000, 0.2)
	if err != nil {
		t.Fatal(err)
	}
	audio := loopback(func(request CaptureRequest) (Capture, error) {
		return Capture{request.SampleRate, [][]float64{make([]float64, request.Frames)}}, nil
	})
	recording, err := Record(t.Context(), audio, stimulus, Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	const checksBeforeSecondSignalWindow = 6
	analysisCtx := &analysisCancelContext{Context: ctx, cancel: cancel, checks: checksBeforeSecondSignalWindow}
	result, err := recording.Analyze(analysisCtx)
	if !errors.Is(err, context.Canceled) || len(result.Channels) != 0 {
		t.Fatalf("analysis returned %d channels and %v, want no channels and context cancellation", len(result.Channels), err)
	}
	if analysisCtx.checks != 0 {
		t.Fatal("analysis continued checking the context after cancellation")
	}
}

func assertNear(t *testing.T, got, want float64) {
	t.Helper()
	const tolerance = 1e-9
	if math.Abs(got-want) > tolerance || math.IsNaN(got) {
		t.Fatalf("got %g, want %g", got, want)
	}
}
