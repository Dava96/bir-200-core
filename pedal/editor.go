package pedal

import (
	"context"
	"fmt"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

// UserIRMetadata identifies a physical user IR slot. An empty Filename
// identifies an unused slot.
type UserIRMetadata struct {
	Name     string
	Filename string
}

// EditorSnapshot holds stored patch blocks, settings and IR slot metadata for
// an editor. UserPatch and UserIRs are indexed by memory or slot minus one.
type EditorSnapshot struct {
	System    system.Settings
	MIDI      midi.ProgramMap
	UserPatch []bank.EncodedBlocks
	UserIRs   []UserIRMetadata
}

// EditorProgress counts completed stored memories and user IR slots.
type EditorProgress struct {
	Loaded int
	Total  int
}

// ReadEditor reads the settings used by the patch editor, stored patches and
// user IR metadata. Use [Session.ReadBackup] for a complete backup that also
// includes IR coefficients and the remaining device tables.
// Progress is optional and runs while the session is locked.
func (s *Session) ReadEditor(ctx context.Context, progress func(EditorProgress)) (*EditorSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := &EditorSnapshot{
		System:    make(system.Settings),
		MIDI:      make(midi.ProgramMap),
		UserPatch: make([]bank.EncodedBlocks, lastMemory),
		UserIRs:   make([]UserIRMetadata, ir.SlotCount),
	}
	if err := s.readSystemBlocks(ctx, result.System); err != nil {
		return nil, err
	}
	if err := s.readBackupBlock(ctx, address{}, result.System, "SETUP%COM", selectionSize); err != nil {
		return nil, err
	}
	if err := s.readBackupBlock(ctx, address{programMapPage}, result.MIDI, midi.ProgramMapKey, midi.LastProgram*hexbyte.PairWidth); err != nil {
		return nil, err
	}
	update := EditorProgress{Total: len(result.UserPatch) + len(result.UserIRs)}
	report := func() {
		if progress != nil {
			progress(update)
		}
		update.Loaded++
	}
	report()
	for index := range result.UserPatch {
		memory := index + firstMemory
		patch, err := s.snapshot(ctx, memory)
		if err != nil {
			return nil, fmt.Errorf("memory %d: %w", memory, err)
		}
		result.UserPatch[index] = patch.encodedBlocks()
		report()
	}
	for index := range result.UserIRs {
		info, err := s.readUserIRMetadata(ctx, index+1)
		if err != nil {
			return nil, fmt.Errorf("user IR slot %d: %w", index+1, err)
		}
		result.UserIRs[index] = info
		report()
	}
	return result, nil
}

// ReadUserIR reads one physical user IR slot. An empty slot returns nil.
func (s *Session) ReadUserIR(ctx context.Context, slot int) (ir.Slot, error) {
	if err := validImpulseResponseSlot(slot); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readBackupSlot(ctx, slot)
}

// ReadUserIRs reads the complete user IR slots. The returned slice is indexed
// by physical slot minus one and contains nil entries for empty slots.
func (s *Session) ReadUserIRs(ctx context.Context) ([]ir.Slot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	slots := make([]ir.Slot, ir.SlotCount)
	if err := s.readUserIRSlots(ctx, slots); err != nil {
		return nil, err
	}
	return slots, nil
}

func (s *Session) readUserIRMetadata(ctx context.Context, slot int) (UserIRMetadata, error) {
	r := impulseResponseRecord{file: make([]byte, impulseResponseFilenameRecordSize)}
	if err := s.readImpulseResponseSection(ctx, slot, impulseResponseSection{impulseResponseFileOffset, r.file}); err != nil {
		return UserIRMetadata{}, err
	}
	end, err := r.usedFilenameBytes()
	if err != nil || end == filenameLengthWidth {
		return UserIRMetadata{}, err
	}
	r.name = make([]byte, ir.NameSize)
	if err := s.readImpulseResponseSection(ctx, slot, impulseResponseSection{0, r.name}); err != nil {
		return UserIRMetadata{}, err
	}
	name, filename, err := ir.DeviceSlotMetadata(r.name, r.file)
	return UserIRMetadata{Name: name, Filename: filename}, err
}
