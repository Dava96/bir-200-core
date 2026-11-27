package pedal

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/ir"
)

func TestReadCompleteBackup(t *testing.T) {
	s, out := setup(t)
	out.data[address{}] = []byte{0, 5}
	out.data[address{0x10, 2, 0x20}] = bytes.Repeat([]byte{3}, 15)
	out.data[address{0x40, 0, 1, 112}] = bytes.Repeat([]byte{1}, 97)
	out.data[address{0x50, 0, 1, 112}] = bytes.Repeat([]byte{2}, 16)
	out.data[address{0x60}] = bytes.Repeat([]byte{4}, 128)
	out.data[address{0x30, 2}] = bytes.Repeat([]byte{7}, 15)
	const slot = 128
	filename := make([]byte, 240)
	copy(filename, []byte{0, 0, 0, 1, 6, 1})
	out.data[impulseResponseAddress(slot, 32)] = filename
	out.data[impulseResponseAddress(slot, 272)] = bytes.Repeat([]byte{9}, 20)
	name := bytes.Repeat([]byte{' '}, 32)
	name[0] = 'X'
	out.data[impulseResponseAddress(slot, 0)] = name
	digits := make([]byte, 240)
	digits[7] = 1
	out.data[impulseResponseAddress(slot, 292)] = digits
	f, err := s.ReadBackup(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	data, err := f.Encode()
	if err != nil {
		t.Fatal(err)
	}
	f, err = backup.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if f.Device != "IR-200" || f.FormatRevision != "0000" || len(f.System) != 20 || f.System["SETUP%COM"][1] != "05" || f.System["SYSTEM%CTRL_EXP"][14] != "03" || f.CabinetFavorites["CABINFO%COM"][336] != "01" || f.MIDI["MIDI%PCMAP"][255] != "02" || f.ImpulseResponseIndex["IRINFO%COM"][127] != "04" {
		t.Fatal("incomplete backup settings")
	}
	if len(f.UserPatch) != 128 || len(f.UserPatch[127]) != 17 || f.UserPatch[127]["PATCH%CTRL_EXP"][14] != "07" {
		t.Fatal("incomplete stored memories")
	}
	if len(f.ImpulseResponseData) != 128 || f.ImpulseResponseData[0] != nil || len(out.writes) != 0 {
		t.Fatal("incorrect slot count, empty slot or unexpected write")
	}
	v := f.ImpulseResponseData[127]
	words, err := v.Coefficients()
	if err != nil || words[0] != 1 {
		t.Fatal("IR coefficients", err)
	}
	n, err := v.Name()
	if err != nil || n != "X" {
		t.Fatal(n, err)
	}
	fn, err := v.Filename()
	if err != nil || fn != "a" {
		t.Fatal(fn, err)
	}
	var fields []string
	if err := json.Unmarshal(v[ir.FilenameKey], &fields); err != nil || fields[259] != "09" {
		t.Fatal("filename padding", err)
	}
}

func TestReadBackupFailure(t *testing.T) {
	s, out := setup(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if f, err := s.ReadBackup(ctx); f != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("cancelled backup", err)
	}
	out.data[impulseResponseAddress(128, 32)] = []byte{1}
	if f, err := s.ReadBackup(context.Background()); f != nil || err == nil || len(out.writes) != 0 {
		t.Fatal("failed final slot", err)
	}
}
