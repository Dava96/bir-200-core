package pedal

import (
	"bytes"
	"context"
	"fmt"

	"github.com/Dava96/bir-200-core/response"
)

// MeasureLive measures the current audio path and returns the selected memory
// alongside the response. It verifies that the memory and live patch bytes
// match immediately before and after capture, including any unsaved edits.
//
// Keep the patch, system settings, and audio routing fixed throughout capture.
// Verification observes the two endpoints and cannot detect changes that are
// reversed before the final read. The transport handles all audio I/O.
func (s *Session) MeasureLive(ctx context.Context, transport response.Transport, stimulus response.Stimulus, options response.Options) (int, response.Result, error) {
	memory, before, err := s.readLiveSnapshot(ctx)
	if err != nil {
		return 0, response.Result{}, fmt.Errorf("read live patch before measurement: %w", err)
	}
	recording, err := response.Record(ctx, transport, stimulus, options)
	if err != nil {
		return 0, response.Result{}, err
	}
	afterMemory, after, err := s.readLiveSnapshot(ctx)
	if err != nil {
		return 0, response.Result{}, fmt.Errorf("read live patch after measurement: %w", err)
	}
	if memory != afterMemory {
		return 0, response.Result{}, fmt.Errorf("selected memory changed from %d to %d during measurement", memory, afterMemory)
	}
	for i := range before {
		if !bytes.Equal(before[i], after[i]) {
			return 0, response.Result{}, fmt.Errorf("live patch block %s changed during measurement", blocks[i].key)
		}
	}
	result, err := recording.Analyze(ctx)
	if err != nil {
		return 0, response.Result{}, err
	}
	return memory, result, nil
}
