package pedal

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/Dava96/bir-200-core/bank"
)

// ErrLivePatchChanged indicates that the current edit buffer differs from
// the patch expected by the caller.
var ErrLivePatchChanged = errors.New("live patch changed on the pedal")

// LivePatchChange records the blocks immediately before an edit and the
// intended result. An interrupted write can leave a mixture of both.
type LivePatchChange struct {
	Memory    int
	Before    bank.EncodedBlocks
	Attempted bank.EncodedBlocks
}

// Matches reports whether memory is the recorded memory and each supported
// block equals the corresponding block in either recorded patch. A nil
// change matches nothing. A match indicates compatibility with a partial
// write. It cannot distinguish front-panel edits that produce the same data.
func (c *LivePatchChange) Matches(memory int, active bank.EncodedBlocks) bool {
	if c == nil || memory != c.Memory || len(active) != len(blocks) {
		return false
	}
	for _, block := range blocks {
		current := active[block.key]
		if len(current) != block.size ||
			(!slices.Equal(current, c.Before[block.key]) && !slices.Equal(current, c.Attempted[block.key])) {
			return false
		}
	}
	return true
}

// ReplaceLive updates the selected memory's edit buffer if its current
// blocks equal expected. It writes and reads back each changed block.
// It returns [ErrLivePatchChanged] if the buffer already differs when read.
// An error or cancellation after the writes start can leave a partial edit.
// Call [Session.ReadLive] before retrying.
func (s *Session) ReplaceLive(ctx context.Context, memory int, expected, target bank.EncodedBlocks) error {
	if err := checkMemory(memory); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkSelection(ctx, memory); err != nil {
		return err
	}
	active, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(active.encodedBlocks(), expected) {
		return ErrLivePatchChanged
	}
	return s.replaceLive(ctx, memory, active, target)
}

// UpdateLiveAfterWrite applies a written patch to the selected memory's edit
// buffer without sending a MIDI Program Change. Pass the stored patches
// before and after the write, indexed by memory minus one. Pass a live change
// to allow its results to be replaced, or nil to accept only the previously
// stored patch. Each changed block is read back after writing.
//
// UpdateLiveAfterWrite returns the selected memory if known, or zero if it
// skipped reading the selection or could not read it. If a changed memory
// contains other live edits, it returns [ErrLivePatchChanged]. An error does
// not undo the stored write and can leave part of the live update applied.
func (s *Session) UpdateLiveAfterWrite(ctx context.Context, previous, written []bank.EncodedBlocks, change *LivePatchChange) (int, error) {
	if len(previous) != len(written) || len(written) > lastMemory {
		return 0, fmt.Errorf("invalid editor memory extent")
	}
	if reflect.DeepEqual(previous, written) {
		return 0, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	memory, err := s.selection(ctx)
	if err != nil {
		return 0, err
	}
	index := memory - firstMemory
	if index >= len(written) || reflect.DeepEqual(previous[index], written[index]) {
		return memory, nil
	}
	active, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		return memory, err
	}
	current := active.encodedBlocks()
	if err := s.checkSelection(ctx, memory); err != nil {
		return 0, err
	}
	if reflect.DeepEqual(current, written[index]) {
		return memory, nil
	}
	if !reflect.DeepEqual(current, previous[index]) && !change.Matches(memory, current) {
		return memory, ErrLivePatchChanged
	}
	return memory, s.replaceLive(ctx, memory, active, written[index])
}

func (s *Session) replaceLive(ctx context.Context, memory int, before snapshot, target bank.EncodedBlocks) error {
	patch, err := bank.DecodePatch(target)
	if err != nil {
		return err
	}
	after, err := encode(patch)
	if err != nil {
		return err
	}
	return s.apply(ctx, editBuffer, memory, before, after)
}
