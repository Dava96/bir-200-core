package pedal

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/bank"
)

func TestReplaceLiveRejectsChangedBufferAndVerifiesWrites(t *testing.T) {
	s, out := setup(t)
	before, target := liveNameAndGain(t, s)
	ctx := t.Context()
	const nameIndex, ampIndex = 0, 1
	name := patchAddress(editBuffer, nameIndex)
	gain := patchAddress(editBuffer, ampIndex)

	out.data[name] = bytes.Repeat([]byte{'P'}, bank.NameSize)
	if err := s.ReplaceLive(ctx, firstMemory, before, target); !errors.Is(err, ErrLivePatchChanged) || len(out.writes) != 0 {
		t.Fatalf("changed buffer: %v, writes %v", err, out.writes)
	}
	delete(out.data, name)
	out.reject = gain
	if err := s.ReplaceLive(ctx, firstMemory, before, target); err == nil || !strings.Contains(err.Error(), "readback differed") {
		t.Fatalf("unverified write: %v", err)
	}
	partial, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		t.Fatal(err)
	}
	current := partial.encodedBlocks()
	change := LivePatchChange{Memory: firstMemory, Before: before, Attempted: target}
	if reflect.DeepEqual(current, before) || reflect.DeepEqual(current, target) ||
		!change.Matches(firstMemory, current) || change.Matches(firstMemory+1, current) {
		t.Fatalf("unexpected partial write match: %v", out.writes)
	}
}

func TestUpdateLiveAfterWriteUsesSelectedBuffer(t *testing.T) {
	for _, tc := range []struct {
		name     string
		selected int
		change   int
		panel    bool
		writes   int
	}{
		{name: "updates selected memory", selected: firstMemory, writes: 2},
		{name: "ignores an unrelated memory", selected: firstMemory + 1},
		{name: "keeps unrelated panel edits", selected: firstMemory, panel: true},
		{name: "replaces the matching preview", selected: firstMemory, change: firstMemory, panel: true, writes: 2},
		{name: "rejects preview for other memory", selected: firstMemory, change: firstMemory + 1, panel: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, out := setup(t)
			port := &recallTestPort{fakeOut: out}
			s.out = port
			out.data[address{}][1] = byte(tc.selected - firstMemory)
			original, target := liveNameAndGain(t, s)
			previous := []bank.EncodedBlocks{original, original}
			written := []bank.EncodedBlocks{target, original}
			const nameIndex = 0
			if tc.panel {
				out.data[patchAddress(editBuffer, nameIndex)] = bytes.Repeat([]byte{'P'}, bank.NameSize)
			}
			var change *LivePatchChange
			if tc.change != 0 {
				active, err := s.snapshot(t.Context(), editBuffer)
				if err != nil {
					t.Fatal(err)
				}
				change = &LivePatchChange{Memory: tc.change, Before: original, Attempted: active.encodedBlocks()}
			}
			memory, err := s.UpdateLiveAfterWrite(t.Context(), previous, written, change)
			if tc.panel && tc.writes == 0 {
				if !errors.Is(err, ErrLivePatchChanged) {
					t.Fatalf("expected panel conflict, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
			if memory != tc.selected || len(out.writes) != tc.writes || len(port.programs) != 0 {
				t.Fatalf("memory %d, writes %v, program changes %v", memory, out.writes, port.programs)
			}
		})
	}
}

func liveNameAndGain(t *testing.T, s *Session) (bank.EncodedBlocks, bank.EncodedBlocks) {
	t.Helper()
	active, err := s.snapshot(t.Context(), editBuffer)
	if err != nil {
		t.Fatal(err)
	}
	patch, err := active.decode()
	if err != nil {
		t.Fatal(err)
	}
	if err := patch.SetName("Editor"); err != nil {
		t.Fatal(err)
	}
	const gain = 74
	if err := patch.Amp().Set(amp.Gain, gain); err != nil {
		t.Fatal(err)
	}
	target, err := patch.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return active.encodedBlocks(), target
}
