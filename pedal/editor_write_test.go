package pedal

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/system"
)

func TestWriteEditorPreservesUnrelatedDeviceChanges(t *testing.T) {
	ctx := context.Background()
	s, out := setup(t)
	before, after := editorNameChange(t, s, "Desktop edit")
	const contrast = 7
	after.System = before.System.Clone()
	if err := after.System.Set(system.LCDContrast, contrast); err != nil {
		t.Fatal(err)
	}
	const secondMemory = 2
	const nameBlock = 0
	selection := address{}
	unrelated := patchAddress(secondMemory, nameBlock)
	panelSelection := []byte{0, 1}
	panelPatch := bytes.Repeat([]byte{'P'}, bank.NameSize)
	out.data[selection] = panelSelection
	out.data[unrelated] = panelPatch

	if err := s.WriteEditor(ctx, before, after, nil); err != nil {
		t.Fatal(err)
	}
	const systemPreferences = 11
	want := []address{systemBlockAddress(systemPreferences), patchAddress(firstMemory, nameBlock)}
	if !slices.Equal(out.writes, want) {
		t.Fatalf("wrote %v, want %v", out.writes, want)
	}
	if !bytes.Equal(out.data[selection], panelSelection) || !bytes.Equal(out.data[unrelated], panelPatch) {
		t.Fatal("write changed an unrelated device value")
	}
}

func TestWriteEditorRejectsChangedPatchBeforeWriting(t *testing.T) {
	ctx := context.Background()
	s, out := setup(t)
	before, after := editorNameChange(t, s, "Desktop edit")
	const contrast = 7
	after.System = before.System.Clone()
	if err := after.System.Set(system.LCDContrast, contrast); err != nil {
		t.Fatal(err)
	}
	const nameBlock = 0
	out.data[patchAddress(firstMemory, nameBlock)] = bytes.Repeat([]byte{'P'}, bank.NameSize)
	err := s.WriteEditor(ctx, before, after, nil)
	if err == nil || !strings.Contains(err.Error(), "changed") || len(out.writes) != 0 {
		t.Fatalf("conflict returned %v and wrote %v", err, out.writes)
	}
}

func TestWriteEditorRejectsChangedCoefficientsInReusedIR(t *testing.T) {
	ctx := context.Background()
	s, out := setup(t)
	before, after := editorNameChange(t, s, "Bundled patch")
	name := bytes.Repeat([]byte{'A'}, ir.NameSize)
	filename := make([]byte, impulseResponseFilenameRecordSize)
	copy(filename, []byte{0, 0, 0, 1, 6, 1})
	coefficients := make([]byte, ir.WireCoefficientSize)
	slot, err := ir.NewSlotFromDevice(name, filename, coefficients)
	if err != nil {
		t.Fatal(err)
	}
	const slotNumber = 1
	before.ImpulseResponseData = []ir.Slot{slot}
	after.ImpulseResponseData = before.ImpulseResponseData
	out.data[impulseResponseAddress(slotNumber, 0)] = name
	for pos := 0; pos < len(filename); pos += impulseResponseReadChunk {
		out.data[impulseResponseAddress(slotNumber, impulseResponseFileOffset+pos)] = filename[pos:min(pos+impulseResponseReadChunk, len(filename))]
	}
	out.data[impulseResponseAddress(slotNumber, impulseResponseCoefficientOffset)] = make([]byte, impulseResponseReadChunk)
	out.data[impulseResponseAddress(slotNumber, impulseResponseCoefficientOffset)][0] = 1

	err = s.WriteEditor(ctx, before, after, []int{slotNumber})
	if err == nil || !strings.Contains(err.Error(), "IR slot 1 changed") || len(out.writes) != 0 {
		t.Fatalf("IR conflict returned %v and wrote %v", err, out.writes)
	}

	out.data[impulseResponseAddress(slotNumber, impulseResponseCoefficientOffset)][0] = 0
	if err := s.WriteEditor(ctx, before, after, []int{slotNumber}); err != nil || len(out.writes) != 1 {
		t.Fatalf("matching reused IR returned %v and wrote %v", err, out.writes)
	}
}

func editorNameChange(t *testing.T, s *Session, name string) (*backup.File, *backup.File) {
	t.Helper()
	initial, err := s.ReadEditor(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	before := &backup.File{System: initial.System, MIDI: initial.MIDI, UserPatch: initial.UserPatch}
	after := *before
	after.UserPatch = slices.Clone(before.UserPatch)
	p, err := after.Patch(firstMemory)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.SetName(name); err != nil {
		t.Fatal(err)
	}
	if err := after.SetPatch(firstMemory, p); err != nil {
		t.Fatal(err)
	}
	return before, &after
}
