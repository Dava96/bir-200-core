package response

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
)

const lastHarmonic = 10

// Point describes one excited frequency and its output-to-stimulus gain.
// Consult Reading.Flags before treating GainDB as a measured response.
type Point struct {
	Hz        float64
	InputDBFS float64
	GainDB    float64
	Reading   Reading
}

// Harmonic describes one observed harmonic of a sine stimulus.
type Harmonic struct {
	Order   int
	Hz      float64
	Reading Reading
}

// Channel contains one channel's response, full-capture peak and optional
// harmonic diagnostics. HarmonicRatio is the root-sum-square H2 through H10
// ratio to the fundamental, expressed as a fraction. The raw ratio includes
// residual noise. HarmonicRatioAvailable requires a usable fundamental and
// all nine harmonic frequencies below Nyquist. Inspect each harmonic's flags
// to determine which contributions clear the measurement thresholds.
type Channel struct {
	Peak                   float64
	Clipped                bool
	Points                 []Point
	Harmonics              []Harmonic
	HarmonicRatio          float64
	HarmonicRatioAvailable bool
}

// Result describes the measurement at the specified sample rate and exact
// stimulus peak and RMS, with one result per recorded channel. Stereo is the
// relative A/B response of the first two channels, if both were recorded.
type Result struct {
	SampleRate   int
	StimulusPeak float64
	StimulusRMS  float64
	Channels     []Channel
	Stereo       StereoCurve
}

// Analyze computes the response from the recorded takes. It returns the context
// error if analysis is canceled.
func (recording Recording) Analyze(ctx context.Context) (Result, error) {
	return analyze(ctx, recording.stimulus, recording.signal, recording.silence, recording.repeat, recording.options)
}

// Analyze measures a response from previously recorded PCM. Pass separate
// signal and silence captures at the stimulus sample rate, with matching channel
// counts and at least [Stimulus.CaptureFrames] frames per channel. Frame zero
// must correspond to playback start.
//
// Repeat may be nil unless Options.Repeat or Options.Extended is set. A non-nil
// repeat capture is analyzed even when Options.Repeat is false.
func Analyze(stimulus Stimulus, signal, silence Capture, repeat *Capture, options Options) (Result, error) {
	return analyze(context.Background(), stimulus, signal, silence, repeat, options)
}

func analyze(ctx context.Context, stimulus Stimulus, signal, silence Capture, repeat *Capture, options Options) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	options.Repeat = options.Repeat || repeat != nil
	options, frames, err := configure(stimulus, options)
	if err != nil {
		return Result{}, err
	}
	for _, capture := range []struct {
		name string
		data Capture
	}{{"signal", signal}, {"silence", silence}} {
		if err := validateCapture(ctx, stimulus, capture.data, frames, len(signal.Channels)); err != nil {
			return Result{}, fmt.Errorf("%s: %w", capture.name, err)
		}
	}
	if options.Repeat {
		if repeat == nil {
			return Result{}, errors.New("independent repeat capture is required")
		}
		if err := validateCapture(ctx, stimulus, *repeat, frames, len(signal.Channels)); err != nil {
			return Result{}, fmt.Errorf("repeat: %w", err)
		}
	}
	bins := slices.Clone(stimulus.bins)
	if len(bins) == 1 {
		for order := twoSided; order <= lastHarmonic && order*bins[0] < stimulus.period/twoSided; order++ {
			bins = append(bins, order*bins[0])
		}
	}
	plan := newFFTPlan(stimulus.period, true)
	input, err := plan.spectra(ctx, stimulus.samples, stimulus.bins, 0, 1, nil)
	if err != nil {
		return Result{}, err
	}
	result := Result{
		SampleRate: stimulus.rate, StimulusPeak: stimulus.peak, StimulusRMS: stimulus.RMS(),
		Channels: make([]Channel, len(signal.Channels)),
	}
	var phases, repeatPhases [stereoChannels][]complex128
	for i, samples := range signal.Channels {
		var repeated []float64
		if repeat != nil {
			repeated = repeat.Channels[i][:frames]
		}
		var phase, repeatPhase []complex128
		if i < stereoChannels && len(signal.Channels) >= stereoChannels {
			phase = make([]complex128, len(bins)*options.Windows)
			if repeat != nil {
				repeatPhase = make([]complex128, len(phase))
			}
			phases[i], repeatPhases[i] = phase, repeatPhase
		}
		channel, err := analyzeChannel(ctx, stimulus, bins, input, samples[:frames], silence.Channels[i][:frames], repeated, options, phase, repeatPhase, &plan)
		if err != nil {
			return Result{}, err
		}
		result.Channels[i] = channel
	}
	if len(signal.Channels) >= stereoChannels {
		result.Stereo = stereoCurve(result.Channels[0], result.Channels[1], phases, repeatPhases, options)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return result, nil
}

func analyzeChannel(ctx context.Context, stimulus Stimulus, bins []int, input []spectralBin, signal, silence, repeat []float64, options Options, phase, repeatPhase []complex128, plan *fftPlan) (Channel, error) {
	signalBins, err := plan.spectra(ctx, signal, bins, options.SettlingFrames, options.Windows, phase)
	if err != nil {
		return Channel{}, err
	}
	noiseBins, err := plan.spectra(ctx, silence, bins, options.SettlingFrames, options.Windows, nil)
	if err != nil {
		return Channel{}, err
	}
	var repeatBins []spectralBin
	if repeat != nil {
		repeatBins, err = plan.spectra(ctx, repeat, bins, options.SettlingFrames, options.Windows, repeatPhase)
		if err != nil {
			return Channel{}, err
		}
	}
	var channel Channel
	for _, capture := range [][]float64{signal, silence, repeat} {
		for _, sample := range capture {
			channel.Peak = max(channel.Peak, math.Abs(sample))
		}
	}
	channel.Clipped = channel.Peak >= options.ClipPeak
	for i, bin := range bins {
		hz := stimulus.binFrequency(bin)
		reading := qualify(signalBins[i], noiseBins[i], options)
		if repeat != nil {
			reading = qualifyRepeat(reading, repeatBins[i], hz, options)
		}
		if channel.Clipped {
			reading.Flags |= Clipped
			reading.Extended = false
		}
		if i < len(input) {
			level := input[i].level
			channel.Points = append(channel.Points, Point{hz, level, reading.LevelDBFS - level, reading})
		} else {
			channel.Harmonics = append(channel.Harmonics, Harmonic{i + 1, hz, reading})
		}
	}
	fundamental := channel.Points[0].Reading
	if len(channel.Harmonics) == lastHarmonic-1 && fundamental.Flags == 0 {
		var power float64
		for _, harmonic := range channel.Harmonics {
			ratio := math.Pow(decibelBase, (harmonic.Reading.LevelDBFS-fundamental.LevelDBFS)/amplitudeDecibels)
			power += ratio * ratio
		}
		channel.HarmonicRatio = math.Sqrt(power)
		channel.HarmonicRatioAvailable = true
	}
	return channel, nil
}
