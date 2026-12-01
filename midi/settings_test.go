package midi_test

import (
	"slices"
	"testing"

	"github.com/Dava96/bir-200-core/midi"
)

func TestControlChangeNumber(t *testing.T) {
	for _, tc := range []struct {
		index, number int
		assigned      bool
	}{
		{-1, 0, false},
		{0, 0, false},
		{1, 1, true},
		{31, 31, true},
		{32, 64, true},
		{63, 95, true},
		{64, 0, false},
	} {
		number, assigned := midi.ControlChangeNumber(tc.index)
		if number != tc.number || assigned != tc.assigned {
			t.Errorf("index %d: got (%d, %t), want (%d, %t)", tc.index, number, assigned, tc.number, tc.assigned)
		}
	}
}

func TestProgramMapClone(t *testing.T) {
	const firstEditedMemory = 2
	original := midi.ProgramMap{
		midi.ProgramMapKey: {"00", "01"},
		"extra":            {"00"},
	}
	cloned := original.Clone()
	if err := cloned.SetDestination(midi.FirstProgram, firstEditedMemory); err != nil {
		t.Fatal(err)
	}
	cloned["extra"][0] = "01"
	delete(cloned, "extra")
	if !slices.Equal(original[midi.ProgramMapKey], []string{"00", "01"}) ||
		!slices.Equal(original["extra"], []string{"00"}) {
		t.Fatalf("clone edits changed the original map: %v", original)
	}
	if (midi.ProgramMap(nil)).Clone() != nil {
		t.Error("cloning a nil map must return nil")
	}
}
