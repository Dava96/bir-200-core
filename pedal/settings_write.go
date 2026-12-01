package pedal

import (
	"bytes"
	"context"
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

// SettingsSnapshot holds global settings and the MIDI program map.
type SettingsSnapshot struct {
	System system.Settings
	MIDI   midi.ProgramMap
}

type editorBlockWrite struct {
	key    string
	addr   address
	before []byte
	after  []byte
}

// WriteSettings writes and verifies the changed global settings and program
// map blocks. Use the settings read from the pedal as previous and apply the
// desired changes to a copy. Each changed block must still match the previous
// or desired data. The selected memory and USB mode cannot be changed with
// this method.
//
// An interruption after writes begin can leave some changes applied. Retry
// with the same snapshots to finish applying blocks that still differ.
func (s *Session) WriteSettings(ctx context.Context, previous, updated SettingsSnapshot) error {
	writes, err := planSettingsWrites(previous, updated)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkBlockWrites(ctx, writes); err != nil {
		return err
	}
	return s.writeBlocks(ctx, writes)
}

func (s *Session) checkBlockWrites(ctx context.Context, writes []editorBlockWrite) error {
	for _, write := range writes {
		if _, err := s.checkBlockWrite(ctx, write); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) writeBlocks(ctx context.Context, writes []editorBlockWrite) error {
	for _, write := range writes {
		needsWrite, err := s.checkBlockWrite(ctx, write)
		if err != nil {
			return err
		}
		if needsWrite {
			if err := s.write(ctx, write.addr, write.after); err != nil {
				return fmt.Errorf("write %s: %w", write.key, err)
			}
		}
	}
	return nil
}

func (s *Session) checkBlockWrite(ctx context.Context, write editorBlockWrite) (bool, error) {
	actual, err := s.read(ctx, write.addr, len(write.before))
	if err != nil {
		return false, fmt.Errorf("read %s: %w", write.key, err)
	}
	if bytes.Equal(actual, write.after) {
		return false, nil
	}
	if !bytes.Equal(actual, write.before) {
		return false, fmt.Errorf("%s changed on the IR-200 since it was loaded", write.key)
	}
	return true, nil
}

func planSettingsWrites(previous, updated SettingsSnapshot) ([]editorBlockWrite, error) {
	var writes []editorBlockWrite
	knownSystem := make(map[string]bool, len(systemBlocks))
	for index, block := range systemBlocks {
		knownSystem[block.key] = true
		if slices.Equal(previous.System[block.key], updated.System[block.key]) {
			continue
		}
		if block.key == "SYSTEM%USB" {
			then, oldErr := previous.System.Value(system.USBMode)
			now, newErr := updated.System.Value(system.USBMode)
			if oldErr != nil || newErr != nil || then != now {
				return nil, fmt.Errorf("change USB mode on the IR-200 with USB disconnected")
			}
		}
		entries, err := settingsBlockWrites(block.key, systemBlockAddress(index), block.size, previous.System, updated.System)
		if err != nil {
			return nil, err
		}
		writes = append(writes, entries...)
	}
	if err := checkSettingsKeys(previous.System, updated.System, knownSystem); err != nil {
		return nil, err
	}
	if err := checkSettingsKeys(previous.MIDI, updated.MIDI, map[string]bool{midi.ProgramMapKey: true}); err != nil {
		return nil, err
	}
	entries, err := settingsBlockWrites(midi.ProgramMapKey, address{programMapPage}, midi.LastProgram*hexbyte.PairWidth, previous.MIDI, updated.MIDI)
	if err != nil {
		return nil, err
	}
	return append(writes, entries...), nil
}

func checkSettingsKeys(previous, updated map[string][]string, supported map[string]bool) error {
	for _, settings := range []map[string][]string{previous, updated} {
		for key := range settings {
			if !supported[key] && !slices.Equal(previous[key], updated[key]) {
				return fmt.Errorf("cannot write %s as a global setting", key)
			}
		}
	}
	return nil
}

func settingsBlockWrites(key string, addr address, size int, previous, updated map[string][]string) ([]editorBlockWrite, error) {
	if slices.Equal(previous[key], updated[key]) {
		return nil, nil
	}
	before, err := restoreBytes(key, previous[key], size)
	if err != nil {
		return nil, err
	}
	after, err := restoreBytes(key, updated[key], size)
	if err != nil {
		return nil, err
	}
	var writes []editorBlockWrite
	for offset := 0; offset < size; offset += impulseResponseWriteChunk {
		end := min(offset+impulseResponseWriteChunk, size)
		if !bytes.Equal(before[offset:end], after[offset:end]) {
			writes = append(writes, editorBlockWrite{
				key: key, addr: midiAddress(addr.linearOffset() + offset),
				before: before[offset:end], after: after[offset:end],
			})
		}
	}
	return writes, nil
}
