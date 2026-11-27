package backup

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/ir"
)

func stereoIRFixture() []byte {
	const frames = 4096
	wav := make([]byte, 44+frames*4)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 2)
	binary.LittleEndian.PutUint32(wav[24:], 48000)
	binary.LittleEndian.PutUint32(wav[28:], 48000*4)
	binary.LittleEndian.PutUint16(wav[32:], 4)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], frames*4)
	for i := 16; i < frames; i++ {
		v := int16(16000 / (1 + i/12))
		for ch := range 2 {
			s := v
			if (i/(7+ch))%2 == 1 {
				s = -s
			}
			binary.LittleEndian.PutUint16(wav[44+4*i+2*ch:], uint16(s))
		}
	}
	return wav
}

func TestImportWAVIntoBackup(t *testing.T) {
	wav := stereoIRFixture()
	f := File{IRData: make([]ir.Slot, ir.SlotCount)}
	f.IRData[0] = ir.Slot{"future": json.RawMessage("17")}
	for ch, slot := range []int{1, 128} {
		if err := f.ImportWAV(slot, "Cabinet example for stereo.wav", wav, ch); err != nil {
			t.Fatal(err)
		}
	}
	encoded, err := f.Encode()
	if err != nil {
		t.Fatal(err)
	}
	round, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(round.IRData, f.IRData) {
		t.Fatal("IR table changed across backup encode/decode")
	}
	for ch, i := range []int{0, 127} {
		s := round.IRData[i]
		name, err := s.Name()
		if want := []string{"[L]Cabinet example ", "[R]Cabinet example "}[ch]; err != nil || name != strings.TrimRight(want, " ") {
			t.Fatal(name, err)
		}
		filename, err := s.Filename()
		if err != nil || filename != "Cabinet example for stereo.wav" {
			t.Fatal(filename, err)
		}
		if data, err := s.EncryptedCoefficients(); err != nil || len(data) != 53696 {
			t.Fatal("invalid encrypted slot")
		}
	}
	if bytes.Equal(f.IRData[0][ir.CoefficientsKey], f.IRData[127][ir.CoefficientsKey]) || string(f.IRData[0]["future"]) != "17" || f.IRData[1] != nil {
		t.Fatal("unrelated data changed or stereo channels collapsed")
	}
	for _, slot := range []int{0, 129} {
		if f.ImportWAV(slot, "new.wav", wav, 0) == nil {
			t.Fatal(slot)
		}
	}
	if f.ImportWAV(1, "bad.wav", nil, 0) == nil || f.ImportIRCoefficients(1, "bad", "bad.wav", nil) == nil {
		t.Fatal("accepted malformed import")
	}
	after, err := f.Encode()
	if err != nil || !bytes.Equal(encoded, after) {
		t.Fatal("failed import changed the file")
	}
}
func TestImportIntoLegacyBackup(t *testing.T) {
	original := []byte(`{"system":{},"userPatch":[],"device":"IR-200","formatRev":"0000"}`)
	f, err := Decode(original)
	if err != nil {
		t.Fatal(err)
	}
	if err = f.ImportWAV(128, "test.wav", nil, 0); err == nil || f.IRData != nil {
		t.Fatal("failed conversion allocated slots")
	}
	if err = f.ImportWAV(128, "test.wav", stereoIRFixture(), 0); err != nil {
		t.Fatal(err)
	}
	out, err := f.Encode()
	if err != nil {
		t.Fatal(err)
	}
	round, err := Decode(out)
	if err != nil || len(round.IRData) != 128 || round.IRData[126] != nil || round.IRData[127] == nil {
		t.Fatal("legacy IR slot table", err)
	}
}
func TestSwapIRSlots(t *testing.T) {
	original := File{IRData: make([]ir.Slot, ir.SlotCount)}
	a := ir.Slot{"future": json.RawMessage(`"a"`)}
	b := ir.Slot{"future": json.RawMessage(`"b"`)}
	original.IRData[0], original.IRData[127] = a, b
	if err := original.SwapIRSlots(1, 128); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original.IRData[0], b) || !reflect.DeepEqual(original.IRData[127], a) {
		t.Fatal("populated records not exchanged")
	}
	if err := original.SwapIRSlots(128, 2); err != nil {
		t.Fatal(err)
	}
	if original.IRData[127] != nil || !reflect.DeepEqual(original.IRData[1], a) {
		t.Fatal("empty slot not exchanged")
	}
	for _, pair := range [][2]int{{1, 129}, {0, 2}} {
		if original.SwapIRSlots(pair[0], pair[1]) == nil {
			t.Fatal(pair)
		}
	}
	if err := original.SwapIRSlots(2, 2); err != nil || !reflect.DeepEqual(original.IRData[1], a) {
		t.Fatal(err)
	}
	var old File
	if err := old.SwapIRSlots(1, 128); err != nil || old.IRData != nil {
		t.Fatal("absent table was altered", err)
	}
}
