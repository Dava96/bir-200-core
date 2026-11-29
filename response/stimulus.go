// Package response measures the driven magnitude response of an audio path.
package response

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"slices"
)

const (
	// IR200SampleRate is the sample rate used for the IR-200 USB measurements.
	IR200SampleRate = 44100

	broadbandPeriod = 8192
	bassPeriod      = 131072
	bassFirstBin    = 60
	bassLastBin     = 118
	bassBinStep     = 2
	broadbandMinHz  = 25
	broadbandMaxHz  = 16000
	broadbandProbes = 113
	crestTrials     = 8
	phaseSeed       = 2040
	phaseStream     = 1
	twoSided        = 2
	minPeriod       = 8
	maxPeriod       = 1 << 20
	minInputDBFS    = -200
)

// Stimulus contains a fixed periodic mono waveform and its excited FFT bins.
// The zero value is invalid. Create a stimulus with one of the constructors.
type Stimulus struct {
	rate, period int
	bins         []int
	samples      []float64
	peak         float64
}

// Broadband creates a logarithmically spaced multisine at the IR-200 sample
// rate, with an 8,192-frame period and frequencies near 27 Hz to 16 kHz.
// Peak is normalized full scale. See [Multisine] for the allowed range.
func Broadband(peak float64) (Stimulus, error) {
	return Multisine(IR200SampleRate, broadbandPeriod, logBins(broadbandMinHz, broadbandMaxHz, broadbandProbes, broadbandPeriod), peak)
}

// DenseBroadband creates a multisine using the dense amp research frequency
// grid from about 21.5 Hz to 20 kHz. It includes the [Broadband] frequencies
// and uses the same 8,192-frame period. Peak uses the units of [Broadband].
func DenseBroadband(peak float64) (Stimulus, error) {
	const minHz, maxHz, probes = 21.53, 20000, 577
	dense := logBins(minHz, maxHz, probes, broadbandPeriod)
	bins := append(dense, logBins(broadbandMinHz, broadbandMaxHz, broadbandProbes, broadbandPeriod)...)
	slices.Sort(bins)
	return Multisine(IR200SampleRate, broadbandPeriod, slices.Compact(bins), peak)
}

func logBins(minHz, maxHz float64, count, period int) []int {
	bins := make([]int, 0, count)
	maxBin := int(math.Floor(maxHz * float64(period) / IR200SampleRate))
	for i := range count {
		hz := minHz * math.Pow(maxHz/minHz, float64(i)/float64(count-1))
		bin := int(math.Round(hz * float64(period) / IR200SampleRate))
		if bin <= maxBin && (len(bins) == 0 || bin > bins[len(bins)-1]) {
			bins = append(bins, bin)
		}
	}
	return bins
}

// FocusedBass creates a 30-tone multisine at 20.19 to 39.70 Hz using a
// 131,072-frame period at the IR-200 sample rate. Peak uses the units of [Broadband].
func FocusedBass(peak float64) (Stimulus, error) {
	var bins []int
	for bin := bassFirstBin; bin <= bassLastBin; bin += bassBinStep {
		bins = append(bins, bin)
	}
	return Multisine(IR200SampleRate, bassPeriod, bins, peak)
}

// Sine creates a single-tone stimulus at the closest FFT bin to hz.
// Use [Stimulus.Frequencies] to get the actual measured frequency.
func Sine(sampleRate, period int, hz, peak float64) (Stimulus, error) {
	bin, err := sineBin(sampleRate, period, hz)
	if err != nil {
		return Stimulus{}, err
	}
	return Multisine(sampleRate, period, []int{bin}, peak)
}

func sineBin(sampleRate, period int, hz float64) (int, error) {
	if !finite(hz) || hz <= 0 || hz >= float64(sampleRate)/twoSided {
		return 0, errors.New("sine frequency must be between zero and Nyquist")
	}
	if period < minPeriod || period > maxPeriod || period&(period-1) != 0 {
		return 0, errors.New("invalid FFT period")
	}
	bin := int(math.Round(hz * float64(period) / float64(sampleRate)))
	if bin <= 0 || bin >= period/twoSided {
		return 0, errors.New("sine frequency rounds to DC or Nyquist")
	}
	return bin, nil
}

// Multisine creates a reproducible, equal-amplitude periodic stimulus.
// Period is a power of two from 8 to 1,048,576 frames. Bins must be strictly
// increasing positive frequencies below Nyquist. Peak is normalized full scale.
// Peak must be positive and at most one. Each tone must exceed -200 dBFS.
// The constructor copies bins and selects a fixed phase set for low crest factor.
func Multisine(sampleRate, period int, bins []int, peak float64) (Stimulus, error) {
	if err := validateStimulus(sampleRate, period, bins); err != nil {
		return Stimulus{}, err
	}
	if !finite(peak) || peak <= 0 || peak > 1 {
		return Stimulus{}, errors.New("stimulus peak must be in (0, 1]")
	}
	samples := make([]float64, period)
	spectrum := make([]complex128, period)
	random := rand.New(rand.NewPCG(phaseSeed, phaseStream))
	trials := 1
	if len(bins) > 1 {
		trials = crestTrials
	}
	bestPeak := math.Inf(1)
	for range trials {
		clear(spectrum)
		for _, bin := range bins {
			coefficient := cmplx.Rect(1, twoSided*math.Pi*random.Float64())
			spectrum[bin] = coefficient
			spectrum[period-bin] = cmplx.Conj(coefficient)
		}
		fft(spectrum)
		var candidatePeak float64
		for _, sample := range spectrum {
			candidatePeak = max(candidatePeak, math.Abs(real(sample)))
		}
		if candidatePeak < bestPeak {
			bestPeak = candidatePeak
			for i, sample := range spectrum {
				samples[i] = real(sample)
			}
		}
	}
	if amplitudeDecibels*math.Log10(twoSided*(peak/bestPeak)) <= minInputDBFS {
		return Stimulus{}, errors.New("stimulus bins must exceed -200 dBFS")
	}
	for i := range samples {
		samples[i] = (samples[i] / bestPeak) * peak
	}
	return Stimulus{sampleRate, period, slices.Clone(bins), samples, peak}, nil
}

// Frequencies returns the excited frequencies in ascending order in Hz.
func (s Stimulus) Frequencies() []float64 {
	hz := make([]float64, len(s.bins))
	for i, bin := range s.bins {
		hz[i] = float64(bin) * float64(s.rate) / float64(s.period)
	}
	return hz
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func fft(samples []complex128) {
	for i, reversed := 1, 0; i < len(samples); i++ {
		bit := len(samples) >> 1
		for ; reversed&bit != 0; bit >>= 1 {
			reversed ^= bit
		}
		reversed ^= bit
		if i < reversed {
			samples[i], samples[reversed] = samples[reversed], samples[i]
		}
	}
	for size := twoSided; size <= len(samples); size *= twoSided {
		half := size / twoSided
		for column := range half {
			rotation := cmplx.Rect(1, -twoSided*math.Pi*float64(column)/float64(size))
			for i := column; i < len(samples); i += size {
				odd := samples[i+half] * rotation
				even := samples[i]
				samples[i], samples[i+half] = even+odd, even-odd
			}
		}
	}
}

func validateStimulus(sampleRate, period int, bins []int) error {
	if sampleRate <= 0 || period < minPeriod || period > maxPeriod || period&(period-1) != 0 {
		return errors.New("invalid sample rate or FFT period")
	}
	if len(bins) == 0 {
		return errors.New("stimulus needs at least one bin")
	}
	for i, bin := range bins {
		if bin <= 0 || bin >= period/twoSided || (i > 0 && bin <= bins[i-1]) {
			return fmt.Errorf("invalid stimulus bin %d", bin)
		}
	}

	return nil
}

// FromPCM imports one exact period of a normalized mono waveform for repeatable
// measurements using an existing stimulus. It copies both arguments. Each
// declared bin must have a peak amplitude above -200 dBFS.
func FromPCM(sampleRate int, samples []float64, bins []int) (Stimulus, error) {
	if err := validateStimulus(sampleRate, len(samples), bins); err != nil {
		return Stimulus{}, err
	}
	var peak float64
	for _, sample := range samples {
		if !finite(sample) || math.Abs(sample) > 1 {
			return Stimulus{}, errors.New("stimulus contains invalid normalized PCM")
		}
		peak = max(peak, math.Abs(sample))
	}
	input, err := spectra(context.Background(), samples, bins, len(samples), 0, 1, nil)
	if err != nil {
		return Stimulus{}, err
	}
	for i, spectrum := range input {
		if spectrum.level <= minInputDBFS {
			return Stimulus{}, fmt.Errorf("stimulus bin %d has no measurable input", bins[i])
		}
	}
	return Stimulus{sampleRate, len(samples), slices.Clone(bins), slices.Clone(samples), peak}, nil
}

// Waveform returns a copy of one period of normalized mono PCM and its sample rate.
func (s Stimulus) Waveform() (sampleRate int, samples []float64) {
	return s.rate, slices.Clone(s.samples)
}

// RMS returns the root-mean-square amplitude of the normalized playback period.
func (s Stimulus) RMS() float64 {
	if len(s.samples) == 0 {
		return 0
	}
	var sum float64
	for _, sample := range s.samples {
		sum += sample * sample
	}
	return math.Sqrt(sum / float64(len(s.samples)))
}
