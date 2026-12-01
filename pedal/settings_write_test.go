package pedal

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

func TestWriteSettingsTouchesChangedBlocksOnly(t *testing.T) {
	ctx := context.Background()
	s, out := setup(t)
	const contrast = 7
	const program = midi.LastProgram
	const destination = 12
	previous, err := s.ReadEditor(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	initial := SettingsSnapshot{System: previous.System, MIDI: previous.MIDI}
	updated := SettingsSnapshot{System: initial.System.Clone(), MIDI: initial.MIDI.Clone()}
	if err := updated.System.Set(system.LCDContrast, contrast); err != nil {
		t.Fatal(err)
	}
	if err := updated.MIDI.SetDestination(program, destination); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteSettings(ctx, initial, updated); err != nil {
		t.Fatal(err)
	}
	const systemPreferences = 11
	want := []address{systemBlockAddress(systemPreferences), midiAddress(address{programMapPage}.linearOffset() + impulseResponseWriteChunk)}
	if !slices.Equal(out.writes, want) {
		t.Fatalf("wrote %v, want %v", out.writes, want)
	}
	got, err := s.ReadEditor(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	level, readErr := got.System.Value(system.LCDContrast)
	memory, mapErr := got.MIDI.Destination(program)
	if level != contrast || memory != destination || readErr != nil || mapErr != nil {
		t.Fatalf("contrast %d and MIDI destination %d, errors %v and %v", level, memory, readErr, mapErr)
	}
	out.writes = nil
	if err := s.WriteSettings(ctx, initial, updated); err != nil || len(out.writes) != 0 {
		t.Fatalf("idempotent retry wrote %v and returned %v", out.writes, err)
	}
}

func TestWriteSettingsChecksConflictsBeforeWriting(t *testing.T) {
	ctx := context.Background()
	s, out := setup(t)
	snapshot, err := s.ReadEditor(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	before := SettingsSnapshot{System: snapshot.System}
	after := SettingsSnapshot{System: before.System.Clone()}
	if err := after.System.SetEnabled(system.PhonesSurround, true); err != nil {
		t.Fatal(err)
	}
	const contrast = 7
	if err := after.System.Set(system.LCDContrast, contrast); err != nil {
		t.Fatal(err)
	}
	const systemPreferences = 11
	const preferenceSize = 7
	out.data[systemBlockAddress(systemPreferences)] = bytes.Repeat([]byte{1}, preferenceSize)
	err = s.WriteSettings(ctx, before, after)
	if err == nil || !strings.Contains(err.Error(), "SYSTEM%PREF changed") || len(out.writes) > 0 {
		t.Fatalf("conflict returned %v, wrote %v", err, out.writes)
	}
}
