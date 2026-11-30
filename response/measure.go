package response

import (
	"context"
	"errors"
	"fmt"
)

const (
	defaultToleranceDB = 0.75
	defaultClipPeak    = 0.98
	defaultWindows     = 3
	maxWindows         = 32
	maxSteppedTones    = 512
)

// Options controls capture duration and qualification. Its zero value uses one
// stimulus period for settling, three analysis windows, and the default
// qualification thresholds.
// Supply nonzero values to override the corresponding defaults. SettlingFrames
// is measured from playback start. Repeat requests an independent second run.
// PhaseToleranceDegrees defaults to five degrees for stereo phase checks.
// Extended admits eligible 20–40 Hz bins at the lower floor only with Repeat.
type Options struct {
	SettlingFrames        int
	Windows               int
	FloorDBFS             float64
	NoiseMarginDB         float64
	ToleranceDB           float64
	ClipPeak              float64
	PhaseToleranceDegrees float64
	Repeat                bool
	Extended              bool
}

// Measure captures silence, the stimulus and an optional independent repeat of
// the stimulus. It measures the path in its current state without editing it.
func Measure(ctx context.Context, transport Transport, stimulus Stimulus, options Options) (Result, error) {
	recording, err := Record(ctx, transport, stimulus, options)
	if err != nil {
		return Result{}, err
	}
	return recording.Analyze(ctx)
}

// MeasureSines runs one independent measurement per supplied frequency in
// ascending order. Do not combine sine-derived gains with multisine bins as
// though they were recorded under the same drive conditions. On a capture
// failure it returns the successful leading results and the error.
func MeasureSines(ctx context.Context, transport Transport, sampleRate, period int, frequencies []float64, peak float64, options Options) ([]Result, error) {
	if len(frequencies) == 0 || len(frequencies) > maxSteppedTones {
		return nil, errors.New("stepped measurement needs 1 to 512 frequencies")
	}
	bins := make([]int, len(frequencies))
	for i, hz := range frequencies {
		bin, err := sineBin(sampleRate, period, hz)
		if err != nil {
			return nil, fmt.Errorf("step %d: %w", i+1, err)
		}
		if i > 0 && bin <= bins[i-1] {
			return nil, errors.New("stepped frequencies must resolve to increasing FFT bins")
		}
		bins[i] = bin
	}
	results := make([]Result, 0, len(bins))
	for i, bin := range bins {
		stimulus, err := Multisine(sampleRate, period, []int{bin}, peak)
		if err != nil {
			return results, err
		}
		result, err := Measure(ctx, transport, stimulus, options)
		if err != nil {
			return results, fmt.Errorf("step %d: %w", i+1, err)
		}
		results = append(results, result)
	}
	return results, nil
}

// CaptureFrames returns the minimum frames per channel for each take. It checks
// the waveform, settling duration and window count. [Record] and [Analyze]
// validate the options that govern repeat captures and qualification.
func (s Stimulus) CaptureFrames(options Options) (int, error) {
	_, frames, err := configureTiming(s, options)
	return frames, err
}

func configureTiming(stimulus Stimulus, options Options) (Options, int, error) {
	if len(stimulus.samples) == 0 {
		return Options{}, 0, errors.New("stimulus has no waveform")
	}
	if options.SettlingFrames == 0 {
		options.SettlingFrames = stimulus.period
	}
	if options.Windows == 0 {
		options.Windows = defaultWindows
	}
	if options.SettlingFrames < 0 || options.SettlingFrames > maxWindows*stimulus.period ||
		options.Windows < twoSided || options.Windows > maxWindows {
		return Options{}, 0, errors.New("invalid settling duration or window count")
	}
	return options, options.SettlingFrames + stimulus.period*options.Windows, nil
}

func configure(stimulus Stimulus, options Options) (Options, int, error) {
	options, frames, err := configureTiming(stimulus, options)
	if err != nil {
		return Options{}, 0, err
	}
	if options.FloorDBFS == 0 {
		options.FloorDBFS = primaryFloorDBFS
	}
	if options.NoiseMarginDB == 0 {
		options.NoiseMarginDB = primaryMarginDB
	}
	if options.ToleranceDB == 0 {
		options.ToleranceDB = defaultToleranceDB
	}
	if options.PhaseToleranceDegrees == 0 {
		options.PhaseToleranceDegrees = defaultPhaseToleranceDegrees
	}
	if options.ClipPeak == 0 {
		options.ClipPeak = defaultClipPeak
	}
	if !finite(options.FloorDBFS) || options.FloorDBFS <= minLevelDBFS || options.FloorDBFS >= 0 ||
		!finite(options.NoiseMarginDB) || options.NoiseMarginDB <= 0 ||
		!finite(options.ToleranceDB) || options.ToleranceDB <= 0 ||
		!finite(options.ClipPeak) || options.ClipPeak <= 0 || options.ClipPeak > 1 ||
		!finite(options.PhaseToleranceDegrees) || options.PhaseToleranceDegrees <= 0 || options.PhaseToleranceDegrees >= halfRevolutionDegrees {
		return Options{}, 0, errors.New("invalid measurement thresholds")
	}
	if options.Extended && !options.Repeat {
		return Options{}, 0, errors.New("extended floor requires an independent repeat")
	}
	return options, frames, nil
}
