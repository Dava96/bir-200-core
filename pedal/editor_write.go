package pedal

import (
	"context"
	"fmt"
	"reflect"
	"slices"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/ir"
)

// WriteEditor writes changes to stored patches, global settings, the MIDI
// program map, and user IR slots. Pass the loaded editor state as before and
// a copy with the edits as after. Leave both IR slices nil if IR data has not
// been loaded. Pass the 1-based slots from patch bundles in requiredIRSlots,
// including slots that reuse an existing IR.
//
// The method checks changed targets against their previous or desired data
// and verifies required IRs before writing patch blocks. Front-panel changes
// can still happen between device messages. Reread affected data after an
// interrupted or failed write because some changes may already be applied.
func (s *Session) WriteEditor(ctx context.Context, before, after *backup.File, requiredIRSlots []int) error {
	if before == nil || after == nil {
		return fmt.Errorf("missing editor state")
	}
	settings, err := planSettingsWrites(SettingsSnapshot{System: before.System, MIDI: before.MIDI}, SettingsSnapshot{System: after.System, MIDI: after.MIDI})
	if err != nil {
		return err
	}
	patches, err := planEditorPatchWrites(before, after)
	if err != nil {
		return err
	}
	slots, err := planEditorIRWrites(before.ImpulseResponseData, after.ImpulseResponseData, requiredIRSlots)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, slot := range slots {
		if _, err := s.checkEditorIR(ctx, slot); err != nil {
			return err
		}
	}
	if err := s.checkBlockWrites(ctx, append(settings, patches...)); err != nil {
		return err
	}
	if err := s.writeBlocks(ctx, settings); err != nil {
		return err
	}
	if err := s.writeEditorIRs(ctx, slots); err != nil {
		return err
	}
	return s.writeBlocks(ctx, patches)
}

func planEditorPatchWrites(before, after *backup.File) ([]editorBlockWrite, error) {
	if len(before.UserPatch) != len(after.UserPatch) || len(after.UserPatch) > lastMemory {
		return nil, fmt.Errorf("invalid editor memory extent")
	}
	var writes []editorBlockWrite
	for i, patch := range after.UserPatch {
		old := before.UserPatch[i]
		if reflect.DeepEqual(old, patch) {
			continue
		}
		memory := i + firstMemory
		if len(old) != len(blocks) || len(patch) != len(blocks) {
			return nil, fmt.Errorf("memory %d: unexpected patch block set", memory)
		}
		if _, err := after.Patch(memory); err != nil {
			return nil, fmt.Errorf("memory %d: %w", memory, err)
		}
		for j, block := range blocks {
			if slices.Equal(old[block.key], patch[block.key]) {
				continue
			}
			label := fmt.Sprintf("memory %d %s", memory, block.key)
			previous, err := restoreBytes(label, old[block.key], block.size)
			if err != nil {
				return nil, err
			}
			updated, err := restoreBytes(label, patch[block.key], block.size)
			if err != nil {
				return nil, err
			}
			writes = append(writes, editorBlockWrite{key: label, addr: patchAddress(memory, j), before: previous, after: updated})
		}
	}
	return writes, nil
}

type editorIRWrite struct {
	number   int
	before   impulseResponseRecord
	after    impulseResponseRecord
	required bool
}

func planEditorIRWrites(before, after []ir.Slot, required []int) ([]editorIRWrite, error) {
	if len(before) != len(after) || len(after) > ir.SlotCount {
		return nil, fmt.Errorf("invalid editor IR extent")
	}
	for _, slot := range required {
		if slot < 1 || slot > len(after) || after[slot-1] == nil {
			return nil, fmt.Errorf("required IR slot %d has no editor data", slot)
		}
	}
	var writes []editorIRWrite
	for i, slot := range after {
		number := i + 1
		needed := slices.Contains(required, number)
		if !needed && reflect.DeepEqual(before[i], slot) {
			continue
		}
		old, err := decodeRestoreSlot(before[i])
		if err != nil {
			return nil, fmt.Errorf("previous IR slot %d: %w", number, err)
		}
		updated, err := decodeRestoreSlot(slot)
		if err != nil {
			return nil, fmt.Errorf("desired IR slot %d: %w", number, err)
		}
		writes = append(writes, editorIRWrite{number: number, before: old, after: updated, required: needed})
	}
	return writes, nil
}

func (s *Session) checkEditorIR(ctx context.Context, write editorIRWrite) (bool, error) {
	actual, err := s.readBackupSlot(ctx, write.number)
	if err != nil {
		return false, fmt.Errorf("read IR slot %d: %w", write.number, err)
	}
	record, err := decodeRestoreSlot(actual)
	if err != nil {
		return false, fmt.Errorf("decode IR slot %d: %w", write.number, err)
	}
	if record.equal(write.after) {
		return false, nil
	}
	if !record.equal(write.before) {
		return false, fmt.Errorf("IR slot %d changed on the IR-200 since it was loaded", write.number)
	}
	return true, nil
}

func (s *Session) writeEditorIRs(ctx context.Context, slots []editorIRWrite) error {
	for _, slot := range slots {
		if slot.before.equal(slot.after) {
			continue
		}
		needsWrite, err := s.checkEditorIR(ctx, slot)
		if err != nil {
			return err
		}
		if !needsWrite {
			continue
		}
		if err := s.writeEditorIR(ctx, slot); err != nil {
			return fmt.Errorf("write IR slot %d: %w", slot.number, err)
		}
	}
	for _, slot := range slots {
		if !slot.required {
			continue
		}
		needsWrite, err := s.checkEditorIR(ctx, slot)
		if err != nil {
			return err
		}
		if needsWrite {
			return fmt.Errorf("IR slot %d changed before the patch write", slot.number)
		}
	}
	return nil
}

func (s *Session) writeEditorIR(ctx context.Context, slot editorIRWrite) error {
	if slot.after.file == nil {
		return s.clearRestoreSlot(ctx, slot.number)
	}
	return s.replaceImpulseResponse(ctx, slot.number, slot.after)
}
