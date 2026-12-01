package pedal

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
	midimsg "gitlab.com/gomidi/midi/v2"
)

// RefreshSelectedMemory recalls a written patch when its memory is still
// selected and the live buffer matches the previous stored patch. Previous
// and written are stored patch blocks indexed by memory minus one. Unchanged
// memories and live buffers already matching the write need no recall.
//
// The recall uses the current MIDI receive channel and program map. An error
// reports a skipped or unverified recall and does not undo a stored write.
func (s *Session) RefreshSelectedMemory(ctx context.Context, previous, written []bank.EncodedBlocks) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if reflect.DeepEqual(previous, written) {
		return nil
	}
	memory, err := s.selection(ctx)
	if err != nil {
		return err
	}
	index := memory - firstMemory
	if index >= len(previous) || index >= len(written) || reflect.DeepEqual(previous[index], written[index]) {
		return nil
	}
	live, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		return err
	}
	record := live.encodedBlocks()
	if reflect.DeepEqual(record, written[index]) {
		return nil
	}
	if !reflect.DeepEqual(record, previous[index]) {
		return fmt.Errorf("memory %d has unsaved front-panel edits", memory)
	}
	channel, program, err := s.recallProgram(ctx, memory)
	if err != nil {
		return err
	}
	if err := s.checkSelection(ctx, memory); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.out.Send(midimsg.ProgramChange(channel, program)); err != nil {
		return fmt.Errorf("recall memory %d: %w", memory, err)
	}
	return s.verifyRecall(ctx, memory, written[index])
}

func (s *Session) recallProgram(ctx context.Context, memory int) (uint8, uint8, error) {
	settings := make(system.Settings)
	for index, block := range systemBlocks {
		if block.key == "SYSTEM%MIDI" {
			if err := s.readBackupBlock(ctx, systemBlockAddress(index), settings, block.key, block.size); err != nil {
				return 0, 0, err
			}
			break
		}
	}
	enabled, err := settings.Enabled(system.ReceiveProgramChange)
	if err != nil {
		return 0, 0, err
	}
	channel, err := settings.Value(system.MIDIReceiveChannel)
	if err != nil {
		return 0, 0, err
	}
	if !enabled || channel == midi.ReceiveOff {
		return 0, 0, fmt.Errorf("MIDI program change reception is disabled")
	}
	mapping := make(midi.ProgramMap)
	if err := s.readBackupBlock(ctx, address{programMapPage}, mapping, midi.ProgramMapKey, midi.LastProgram*hexbyte.PairWidth); err != nil {
		return 0, 0, err
	}
	for program := midi.FirstProgram; program <= midi.LastProgram; program++ {
		destination, err := mapping.Destination(program)
		if err == nil && int(destination) == memory {
			return uint8(channel - midi.FirstChannel), uint8(program - midi.FirstProgram), nil
		}
	}
	return 0, 0, fmt.Errorf("no MIDI program change maps to memory %d", memory)
}

func (s *Session) verifyRecall(ctx context.Context, memory int, written bank.EncodedBlocks) error {
	ctx, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	ticker := time.NewTicker(writeSettle)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("verify recall of memory %d: %w", memory, ctx.Err())
		case <-ticker.C:
			if err := s.checkSelection(ctx, memory); err != nil {
				return err
			}
			live, err := s.snapshot(ctx, editBuffer)
			if err != nil {
				return err
			}
			if reflect.DeepEqual(live.encodedBlocks(), written) {
				return s.checkSelection(ctx, memory)
			}
		}
	}
}
