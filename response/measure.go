package response

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"slices"
)

const (
	decibelBase        = 10
	primaryFloorDBFS   = -105
	primaryMarginDB    = 15
	extendedFloorDBFS  = -130
	extendedMarginDB   = 20
	defaultToleranceDB = 0.75
	defaultClipPeak    = 0.98
	defaultWindows     = 3
	maxWindows         = 32
	lastHarmonic       = 10
	minLevelDBFS       = -300
	amplitudeDecibels  = 20
)

// CaptureRequest describes a continuous playback and recording operation.
// Play Period repeatedly from frame zero, or play digital silence if Silent
// is true. Duplication to the desired playback channels is the host's job.
type CaptureRequest struct {
	SampleRate int
	Period     []float64
	Frames     int
	Silent     bool
}

// Capture contains normalized, deinterleaved PCM. Channel order is supplied by
// the host, typically left then right. Frame zero corresponds to playback start.
type Capture struct {
	SampleRate int
	Channels   [][]float64
}

// Transport plays and records one request at its exact sample rate. The capture
// must cover all requested frames without dropouts or inserted silence. Host
// adapters must align the timeline and use the same routing for every request.
type Transport interface {
	Capture(context.Context, CaptureRequest) (Capture, error)
}

// Options controls capture duration and qualification. Its zero value uses one
// settling period, three analysis windows and the primary research thresholds.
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

// Flags identifies why an individual reading was rejected. Multiple flags can
// be present. A reading is usable when Flags is zero.
type Flags uint8

const (
	BelowFloor Flags = 1 << iota
	BelowNoise
	Unstable
	RepeatMismatch
	Clipped
	UnqualifiedRepeat
)

// Reading describes one spectral peak. Levels are peak dBFS using a -300 dBFS
// reporting floor for digital zero and smaller values. RepeatDeltaDB is zero
// when no independent repeat was supplied. Extended marks newly admitted bins.
type Reading struct {
	LevelDBFS      float64
	NoiseDBFS      float64
	WindowSpreadDB float64
	RepeatDeltaDB  float64
	Flags          Flags
	Extended       bool
}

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

// Measure captures silence, the stimulus and an optional independent repeat of
// the stimulus. It measures the path in its current state without editing it.
func Measure(ctx context.Context, transport Transport, stimulus Stimulus, options Options) (Result, error) {
	recording, err := Record(ctx, transport, stimulus, options)
	if err != nil {
		return Result{}, err
	}
	return recording.Analyze(ctx)
}

// Recording holds the PCM takes and analysis settings collected by [Record].
type Recording struct {
	stimulus Stimulus
	options  Options
	signal   Capture
	silence  Capture
	repeat   *Capture
}

// Record captures silence, the stimulus and any requested repeat. It owns
// copies of the captured PCM so the transport can reuse its buffers. Call
// [Recording.Analyze] to compute the response after verifying the capture setup.
func Record(ctx context.Context, transport Transport, stimulus Stimulus, options Options) (Recording, error) {
	if transport == nil {
		return Recording{}, errors.New("capture transport is required")
	}
	options, frames, err := configure(stimulus, options)
	if err != nil {
		return Recording{}, err
	}
	record := func(silent bool) (Capture, error) {
		if err := ctx.Err(); err != nil {
			return Capture{}, err
		}
		request := CaptureRequest{stimulus.rate, slices.Clone(stimulus.samples), frames, silent}
		capture, err := transport.Capture(ctx, request)
		if err != nil {
			return Capture{}, err
		}
		if err := ctx.Err(); err != nil {
			return Capture{}, err
		}
		if err := validateCaptureShape(stimulus, capture, frames, 0); err != nil {
			return Capture{}, err
		}
		capture.Channels = slices.Clone(capture.Channels)
		for i, channel := range capture.Channels {
			capture.Channels[i] = slices.Clone(channel[:frames])
		}
		return capture, nil
	}
	silence, err := record(true)
	if err != nil {
		return Recording{}, fmt.Errorf("capture silence: %w", err)
	}
	signal, err := record(false)
	if err != nil {
		return Recording{}, fmt.Errorf("capture stimulus: %w", err)
	}
	var repeat *Capture
	if options.Repeat {
		capture, err := record(false)
		if err != nil {
			return Recording{}, fmt.Errorf("capture independent repeat: %w", err)
		}
		repeat = &capture
	}
	return Recording{stimulus: stimulus, options: options, signal: signal, silence: silence, repeat: repeat}, nil
}

// Analyze computes the response from the recorded takes. It returns the context
// error if analysis is canceled.
func (recording Recording) Analyze(ctx context.Context) (Result, error) {
	return analyze(ctx, recording.stimulus, recording.signal, recording.silence, recording.repeat, recording.options)
}

// Analyze measures previously recorded PCM with the same requirements as
// [Measure]. Pass a separate silence capture. An independent repeat may be
// supplied even if Options.Repeat is false. Options.Extended requires it.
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
	input, err := spectra(ctx, stimulus.samples, stimulus.bins, stimulus.period, 0, 1, nil)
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
		channel, err := analyzeChannel(ctx, stimulus, bins, input, samples[:frames], silence.Channels[i][:frames], repeated, options, phase, repeatPhase)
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

func configure(stimulus Stimulus, options Options) (Options, int, error) {
	if len(stimulus.samples) == 0 {
		return Options{}, 0, errors.New("stimulus has no waveform")
	}
	if options.SettlingFrames == 0 {
		options.SettlingFrames = stimulus.period
	}
	if options.Windows == 0 {
		options.Windows = defaultWindows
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
	if options.SettlingFrames < 0 || options.SettlingFrames > maxWindows*stimulus.period ||
		options.Windows < twoSided || options.Windows > maxWindows {
		return Options{}, 0, errors.New("invalid settling duration or window count")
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
	return options, options.SettlingFrames + stimulus.period*options.Windows, nil
}

func validateCaptureShape(stimulus Stimulus, capture Capture, frames, channels int) error {
	if capture.SampleRate != stimulus.rate {
		return fmt.Errorf("sample rate is %d, expected %d", capture.SampleRate, stimulus.rate)
	}
	if len(capture.Channels) == 0 || (channels != 0 && len(capture.Channels) != channels) {
		return errors.New("unexpected capture channel count")
	}
	for i, channel := range capture.Channels {
		if len(channel) < frames {
			return fmt.Errorf("channel %d contains %d frames, need %d", i, len(channel), frames)
		}
	}
	return nil
}

func validateCapture(ctx context.Context, stimulus Stimulus, capture Capture, frames, channels int) error {
	if err := validateCaptureShape(stimulus, capture, frames, channels); err != nil {
		return err
	}
	for i, channel := range capture.Channels {
		if err := ctx.Err(); err != nil {
			return err
		}
		for _, sample := range channel[:frames] {
			if !finite(sample) || math.Abs(sample) > 1 {
				return fmt.Errorf("channel %d contains invalid normalized PCM", i)
			}
		}
	}
	return nil
}

type spectralBin struct {
	level, spread float64
}

func spectra(ctx context.Context, samples []float64, bins []int, period, settle, windows int, phases []complex128) ([]spectralBin, error) {
	values := make([]float64, len(bins)*windows)
	spectrum := make([]complex128, period)
	for window := range windows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		start := settle + window*period
		for i, sample := range samples[start : start+period] {
			spectrum[i] = complex(sample, 0)
		}
		fft(spectrum)
		for i, bin := range bins {
			amplitude := cmplx.Abs(spectrum[bin])
			if phases != nil && amplitude > 0 {
				phases[i*windows+window] = spectrum[bin] / complex(amplitude, 0)
			}
			magnitude := twoSided * amplitude / float64(period)
			values[i*windows+window] = max(minLevelDBFS, amplitudeDecibels*math.Log10(magnitude))
		}
	}
	result := make([]spectralBin, len(bins))
	for i := range result {
		sorted := values[i*windows : (i+1)*windows]
		slices.Sort(sorted)
		median := (sorted[windows/twoSided] + sorted[(windows-1)/twoSided]) / twoSided
		result[i] = spectralBin{median, sorted[windows-1] - sorted[0]}
	}
	return result, nil
}

func analyzeChannel(ctx context.Context, stimulus Stimulus, bins []int, input []spectralBin, signal, silence, repeat []float64, options Options, phase, repeatPhase []complex128) (Channel, error) {
	signalBins, err := spectra(ctx, signal, bins, stimulus.period, options.SettlingFrames, options.Windows, phase)
	if err != nil {
		return Channel{}, err
	}
	noiseBins, err := spectra(ctx, silence, bins, stimulus.period, options.SettlingFrames, options.Windows, nil)
	if err != nil {
		return Channel{}, err
	}
	var repeatBins []spectralBin
	if repeat != nil {
		repeatBins, err = spectra(ctx, repeat, bins, stimulus.period, options.SettlingFrames, options.Windows, repeatPhase)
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
		hz := float64(bin) * float64(stimulus.rate) / float64(stimulus.period)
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

func qualify(signal, noise spectralBin, options Options) Reading {
	reading := Reading{LevelDBFS: signal.level, NoiseDBFS: noise.level, WindowSpreadDB: signal.spread}
	if signal.level <= options.FloorDBFS {
		reading.Flags |= BelowFloor
	}
	if signal.level-noise.level < options.NoiseMarginDB {
		reading.Flags |= BelowNoise
	}
	if signal.spread > options.ToleranceDB {
		reading.Flags |= Unstable
	}
	return reading
}

func qualifyRepeat(reading Reading, repeat spectralBin, hz float64, options Options) Reading {
	reading.RepeatDeltaDB = math.Abs(reading.LevelDBFS - repeat.level)
	if reading.RepeatDeltaDB > options.ToleranceDB {
		reading.Flags |= RepeatMismatch
	}
	const extendedMinHz, extendedMaxHz = 20, 40
	primaryRepeat := qualify(repeat, spectralBin{level: reading.NoiseDBFS}, options)
	if options.Extended && hz >= extendedMinHz && hz <= extendedMaxHz && reading.Flags&(Unstable|RepeatMismatch) == 0 {
		extendedOptions := options
		extendedOptions.FloorDBFS = extendedFloorDBFS
		extendedOptions.NoiseMarginDB = extendedMarginDB
		extendedRepeat := qualify(repeat, spectralBin{level: reading.NoiseDBFS}, extendedOptions)
		extendedReading := qualify(spectralBin{reading.LevelDBFS, reading.WindowSpreadDB}, spectralBin{level: reading.NoiseDBFS}, extendedOptions)
		if extendedReading.Flags == 0 && extendedRepeat.Flags == 0 && (reading.Flags != 0 || primaryRepeat.Flags != 0) {
			reading.Extended = true
			reading.Flags = 0
			return reading
		}
	}
	if primaryRepeat.Flags != 0 {
		reading.Flags |= UnqualifiedRepeat
	}
	return reading
}

const maxSteppedTones = 512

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

// CaptureFrames returns the minimum number of frames per channel required by
// [Analyze] for the stimulus and options.
func (s Stimulus) CaptureFrames(options Options) (int, error) {
	_, frames, err := configure(s, options)
	return frames, err
}
