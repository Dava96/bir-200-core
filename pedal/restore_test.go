package pedal

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/ir"
)

func TestRestoreBackupWritesAndVerifiesDifferences(t *testing.T) {
	s, out := setup(t)
	ctx := context.Background()
	f, err := s.ReadBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	out.reject = address{0x7f}
	f.System["SYSTEM%PHONES"][0] = "01"
	f.UserPatch[127]["PATCH%CTRL_EXP"][0] = "01"
	f.CabinetFavorites["CABINFO%COM"][336] = "01"
	f.MIDI["MIDI%PCMAP"][255] = "01"
	f.ImpulseResponseIndex["IRINFO%COM"][127] = "01"
	f.System["SETUP%COM"][1] = "01"
	if err := s.RestoreBackup(ctx, f); err != nil {
		t.Fatal(err)
	}
	if len(out.writes) != 6 || out.writes[len(out.writes)-1] != (address{}) {
		t.Fatal(out.writes)
	}
	out.writes = nil
	if err := s.RestoreBackup(ctx, f); err != nil || len(out.writes) != 0 {
		t.Fatal(err, out.writes)
	}
}

func TestRestorePreflight(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*backup.File)
	}{
		{"wrong device", func(f *backup.File) { f.Device = "IR-2" }},
		{"revision", func(f *backup.File) { f.FormatRevision = "0001" }},
		{"invalid selection", func(f *backup.File) { f.System["SETUP%COM"] = []string{"08", "00"} }},
		{"missing IR bank", func(f *backup.File) { f.ImpulseResponseData = nil }},
		{"unknown patch block", func(f *backup.File) { f.UserPatch[127]["FUTURE"] = []string{"00"} }},
		{"short table", func(f *backup.File) { f.MIDI["MIDI%PCMAP"] = []string{"00"} }},
		{"non MIDI byte", func(f *backup.File) { f.System["SYSTEM%PHONES"][0] = "80" }},
		{"malformed IR", func(f *backup.File) {
			f.ImpulseResponseData[127] = ir.Slot{ir.CoefficientsKey: json.RawMessage(`"xx"`)}
		}},
		{"USB mode mismatch", func(f *backup.File) { f.System["SYSTEM%USB"][0] = "01" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, out := setup(t)
			ctx := context.Background()
			f, err := s.ReadBackup(ctx)
			if err != nil {
				t.Fatal(err)
			}
			f.UserPatch[0]["PATCH%CTRL_EXP"][0] = "01"
			tc.edit(f)
			if err := s.RestoreBackup(ctx, f); err == nil || len(out.writes) != 0 {
				t.Fatal(err, out.writes)
			}
		})
	}
}

type driftingRestorePort struct {
	*fakeOut
	reads int
}

func (p *driftingRestorePort) Send(msg []byte) error {
	a := address(msg[9:13])
	if a == (address{favoritesPage}) && msg[8] == requestData {
		p.reads++
		if p.reads == 2 {
			p.data[a] = make([]byte, impulseResponseReadChunk)
			p.data[a][0] = 1
		}
	}
	return p.fakeOut.Send(msg)
}

func TestRestoreDetectsFinalReadbackMismatch(t *testing.T) {
	s, out := setup(t)
	ctx := context.Background()
	f, err := s.ReadBackup(ctx)
	if err != nil {
		t.Fatal(err)
	}
	s.out = &driftingRestorePort{fakeOut: out}
	if err := s.RestoreBackup(ctx, f); err == nil || !strings.Contains(err.Error(), "final verification: CABINFO%COM") {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(ctx)
	cancel()
	if err := s.RestoreBackup(ctx, f); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestRestorePopulatedAndEmptyIRSlot(t *testing.T) {
	in := new(fakeIn)
	device := &impulseResponseTestPort{in: in, base: impulseResponseBase, memory: make([]byte, impulseResponseSlotStride), trimFilenameWrites: true}
	s, err := Open(in, device)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	name := make([]byte, ir.NameSize)
	name[0] = 'A'
	filename := make([]byte, impulseResponseFilenameRecordSize)
	copy(filename, []byte{0, 0, 0, 1, 6, 1})
	filename[len(filename)-1] = 9
	digits := make([]byte, ir.WireCoefficientSize)
	digits[len(digits)-1] = 15
	slot, err := ir.NewSlotFromDevice(name, filename, digits)
	if err != nil {
		t.Fatal(err)
	}
	want, err := decodeRestoreSlot(slot)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := s.syncRestoreSlot(ctx, 1, want, true); err != nil {
		t.Fatal(err)
	}
	if err := s.syncRestoreSlot(ctx, 1, want, false); err != nil {
		t.Fatal(err)
	}
	device.memory[impulseResponseCoefficientOffset+len(digits)-1] ^= 1
	if err := s.syncRestoreSlot(ctx, 1, want, false); err == nil {
		t.Fatal("missed a changed coefficient")
	}
	if err := s.syncRestoreSlot(ctx, 1, impulseResponseRecord{}, true); err != nil {
		t.Fatal(err)
	}
	if got, err := s.readBackupSlot(ctx, 1); err != nil || got != nil {
		t.Fatal("slot still occupied", err)
	}
}
