package pedal

import (
	"bytes"
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/ir"
	midimsg "gitlab.com/gomidi/midi/v2"
)

func TestReadEditorSkipsIRAudioAndReportsProgress(t *testing.T) {
	s, out := setup(t)
	const slot = ir.SlotCount
	const testName = "Test IR"
	filename := make([]byte, impulseResponseReadChunk)
	copy(filename, []byte{0, 0, 0, 1, 6, 1})
	out.data[impulseResponseAddress(slot, impulseResponseFileOffset)] = filename
	out.data[impulseResponseAddress(slot, 0)] = []byte(testName + strings.Repeat(" ", ir.NameSize-len(testName)))
	out.data[impulseResponseAddress(slot, impulseResponseCoefficientOffset)] = []byte{1}
	var progress []EditorProgress
	editor, err := s.ReadEditor(context.Background(), func(update EditorProgress) {
		progress = append(progress, update)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(editor.UserPatch) != lastMemory || editor.UserIRs[slot-1] != (UserIRMetadata{Name: testName, Filename: "a"}) ||
		editor.UserIRs[0] != (UserIRMetadata{}) || len(out.writes) != 0 {
		t.Fatal("incorrect editor snapshot or unexpected write")
	}
	if len(progress) != lastMemory+ir.SlotCount+1 {
		t.Fatalf("received %d progress updates", len(progress))
	}
	for loaded, update := range progress {
		if update.Loaded != loaded || update.Total != lastMemory+ir.SlotCount {
			t.Fatalf("incorrect progress update: %+v", update)
		}
	}
}

type recallTestPort struct {
	*fakeOut
	programs [][]byte
}

func (p *recallTestPort) Send(message []byte) error {
	if len(message) == len(midimsg.ProgramChange(0, 0)) {
		p.programs = append(p.programs, bytes.Clone(message))
		for index := range blocks {
			p.data[patchAddress(editBuffer, index)] = p.data[patchAddress(firstMemory, index)]
		}
		return nil
	}
	return p.fakeOut.Send(message)
}

func TestRefreshSelectedMemory(t *testing.T) {
	for _, test := range []struct {
		name        string
		unsaved     bool
		midiOff     bool
		otherMemory bool
		wantError   string
	}{
		{name: "recalls using the mapped program"},
		{name: "keeps unsaved panel edits", unsaved: true, wantError: "unsaved front-panel edits"},
		{name: "honors receive settings", midiOff: true, wantError: "reception is disabled"},
		{name: "leaves the current effect alone for a different patch", otherMemory: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx := context.Background()
			s, out := setup(t)
			port := &recallTestPort{fakeOut: out}
			s.out = port
			midiSettings := make([]byte, 18)
			midiSettings[2], midiSettings[4] = 2, 1
			if test.midiOff {
				midiSettings[4] = 0
			}
			out.data[address{systemPage, 1, 0x20}] = midiSettings
			programMap := make([]byte, impulseResponseReadChunk)
			programMap[3] = firstMemory
			out.data[address{programMapPage}] = programMap

			previous, err := s.snapshot(ctx, editBuffer)
			if err != nil {
				t.Fatal(err)
			}
			before := []bank.EncodedBlocks{previous.encodedBlocks(), previous.encodedBlocks()}
			after := slices.Clone(before)
			target := firstMemory
			if test.otherMemory {
				target++
			}
			const nameBlock = 0
			out.data[patchAddress(target, nameBlock)] = bytes.Repeat([]byte{'A'}, bank.NameSize)
			stored, err := s.snapshot(ctx, target)
			if err != nil {
				t.Fatal(err)
			}
			after[target-1] = stored.encodedBlocks()
			if test.unsaved {
				out.data[patchAddress(editBuffer, nameBlock)] = bytes.Repeat([]byte{'B'}, bank.NameSize)
			}
			result := s.RefreshSelectedMemory(ctx, before, after)
			if test.wantError != "" {
				if result == nil || !strings.Contains(result.Error(), test.wantError) || len(port.programs) != 0 {
					t.Fatalf("refresh returned %v, sent %v", result, port.programs)
				}
				return
			}
			if result != nil {
				t.Fatal(result)
			}
			var want [][]byte
			if !test.otherMemory {
				want = [][]byte{midimsg.ProgramChange(2, 1)}
			}
			if !reflect.DeepEqual(port.programs, want) {
				t.Fatalf("sent %v, want %v", port.programs, want)
			}
		})
	}
}
