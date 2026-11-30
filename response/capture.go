package response

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
)

// CaptureRequest describes a continuous playback and recording operation.
// SampleRate is in Hz. Frames is the total number of frames to record per
// channel. Repeat Period from frame zero, or play digital silence if Silent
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

// Recording holds the PCM takes and analysis settings collected by [Record].
type Recording struct {
	stimulus Stimulus
	options  Options
	signal   Capture
	silence  Capture
	repeat   *Capture
}

// Record captures silence, the stimulus and any requested repeat. It returns
// a zero [Recording] if any take fails. It copies each take before requesting
// the next one, so the transport can reuse its buffers on the next call. Call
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
