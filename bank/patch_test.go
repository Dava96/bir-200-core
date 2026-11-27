package bank_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

func sample() map[string][]string {
	channel := strings.Fields("00 00 14 14 14 0E 01 14 17 01 14 14 14 14 14 14 14 14 14 14 14 14")
	return map[string][]string{
		bank.NameKey:          strings.Fields("4E 41 54 55 52 41 4C 20 31 20 20 20 20 20 20 20"),
		bank.InputKey:         {"01"},
		"PATCH%CTRL_FSW_DOWN": strings.Fields("00 00 00 00 00 00"),
		"PATCH%CTRL_FSW_UP":   strings.Fields("00 00 01 00 00 00"),
		"PATCH%CTRL_CTL1":     strings.Fields("01 00 01 00 00 00"),
		"PATCH%CTRL_CTL2":     strings.Fields("02 00 01 00 00 00"),
		expression.Key:        strings.Fields("01 00 78 00 64 00 64 00 00 0C 08 00 00 0C 08"),
		amp.Key:               strings.Fields("01 37 31 3D 38 47 01 00 32"),
		eq.PatchKey:           {"01"}, eq.PatchKey + "_A": channel, eq.PatchKey + "_B": slices.Clone(channel),
		ambience.Key:        {"00", "03", "1A", "32", "19"},
		cabinet.Key:         {"01", "01", "00"},
		"PATCH%CAB_A":       {"00", "00", "00", "09", "64", "00"},
		"PATCH%CAB_B":       {"00", "00", "00", "01", "64", "00"},
		noisesuppressor.Key: {"1E", "1E"},
		sendreturn.Key:      strings.Fields("00 00 06 04 06 04 00 00"),
		"PATCH%UNMAPPED":    {"X", "01"},
	}
}

func TestCompactPatch(t *testing.T) {
	record, want := sample(), sample()
	p, err := bank.DecodePatch(record)
	if err != nil {
		t.Fatal(err)
	}
	if size := unsafe.Sizeof(cabinet.Block{}); size != uintptr(cabinet.BlockSize+2*cabinet.ChannelSize) {
		t.Fatalf("cabinet occupies %d bytes", size)
	}
	if size := unsafe.Sizeof(ambience.Block{}); size != uintptr(ambience.BlockSize) {
		t.Fatalf("ambience occupies %d bytes", size)
	}
	if size := unsafe.Sizeof(expression.Block{}); size != uintptr(expression.BlockSize) {
		t.Fatalf("expression occupies %d bytes", size)
	}
	if size := unsafe.Sizeof(amp.Block{}); size != 9 {
		t.Fatal(size)
	}
	if size := unsafe.Sizeof(noisesuppressor.Block{}); size != uintptr(noisesuppressor.BlockSize) {
		t.Fatalf("noise suppressor occupies %d bytes, want %d", size, noisesuppressor.BlockSize)
	}
	if size := unsafe.Sizeof(sendreturn.Block{}); size != uintptr(sendreturn.BlockSize) {
		t.Fatalf("send/return occupies %d bytes, want %d", size, sendreturn.BlockSize)
	}
	if size := unsafe.Sizeof(eq.Block{}); size != 45 {
		t.Fatal(size)
	}
	for _, hexStrings := range record {
		clear(hexStrings)
	}
	if err := p.Amp().SetModel(amp.ConcertBass); err != nil {
		t.Fatal(err)
	}
	if err := p.EQ().SetFrequency(eq.B, eq.HighMid, eq.Freq16000Hz); err != nil {
		t.Fatal(err)
	}
	if err := p.SendReturn().Set(sendreturn.SendLevel, 150); err != nil {
		t.Fatal(err)
	}
	if err := p.NoiseSuppressor().Set(noisesuppressor.Threshold, noisesuppressor.ThresholdOff); err != nil {
		t.Fatal(err)
	}
	want[noisesuppressor.Key][0] = "00"
	p.Cabinet().SetLinked(false)
	if err := p.Cabinet().SetSelection(cabinet.B, cabinet.LastUserIR); err != nil {
		t.Fatal(err)
	}
	want[cabinet.KeyB] = []string{"00", "01", "05", "00", "64", "00"}
	want[cabinet.Key][0] = "00"
	if err := p.Ambience().SetTone(ambience.MinTone); err != nil {
		t.Fatal(err)
	}
	want[ambience.Key][3] = "00"
	if err := p.ExpressionPedal().SetFunction(expression.SendLevel); err != nil {
		t.Fatal(err)
	}
	want[expression.Key][0] = "04"
	want[amp.Key][0] = "0B"
	for _, side := range []string{"_A", "_B"} {
		want[eq.PatchKey+side][8] = "1D"
	}
	want[sendreturn.Key][2], want[sendreturn.Key][3] = "09", "06"
	got, err := p.Encode()
	if err != nil || !maps.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Fatal(got, err)
	}
	for _, v := range got {
		clear(v)
	}
	got, err = p.Encode()
	if err != nil || !maps.EqualFunc(got, want, slices.Equal[[]string]) {
		t.Fatal("output aliases patch", err)
	}
}

func TestPatchPreservesUnknownValues(t *testing.T) {
	record := sample()
	record[noisesuppressor.Key] = []string{"ff", "1e", "extension"}
	record[cabinet.Key] = []string{"ff", "fe", "1a", "extra"}
	record[ambience.Key] = []string{"ff", "fe", "00", "ab", "fc", "extra"}
	record[expression.Key][0] = "ff"
	record[expression.Key] = append(record[expression.Key], "extra")
	record[amp.Key][0] = "fe"
	record[eq.PatchKey][0] = "00"
	record[eq.PatchKey+"_A"][eq.Mode] = "FE"
	record[eq.PatchKey+"_B"] = append(record[eq.PatchKey+"_B"], "extension")
	record[sendreturn.Key] = append(record[sendreturn.Key], "")
	p, err := bank.DecodePatch(record)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Amp().Model(); err == nil {
		t.Fatal("accepted unknown model")
	}
	if err := p.Amp().Set(amp.Gain, 120); err != nil {
		t.Fatal(err)
	}
	if err := p.EQ().Set(eq.B, eq.LowGain, 2); err != nil {
		t.Fatal(err)
	}
	if err := p.SendReturn().SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	record[amp.Key][amp.Gain] = "78"
	record[eq.PatchKey+"_B"][eq.LowGain] = "16"
	record[sendreturn.Key][0] = "01"
	got, err := p.Encode()
	if err != nil || !maps.EqualFunc(record, got, slices.Equal[[]string]) {
		t.Fatal(got, err)
	}
}

func TestDecodePatchRejectsMalformedHex(t *testing.T) {
	for _, tc := range []struct {
		key    string
		offset int
	}{
		{expression.Key, 14}, {ambience.Key, 4}, {cabinet.KeyA, 3}, {cabinet.KeyB, 5}, {cabinet.Key, 2}, {noisesuppressor.Key, 1}, {amp.Key, 5}, {eq.PatchKey, 0}, {eq.PatchKey + "_A", 21}, {eq.PatchKey + "_B", 1}, {sendreturn.Key, 6},
	} {
		t.Run(tc.key, func(t *testing.T) {
			record := sample()
			record[tc.key][tc.offset] = "XY"
			patch, err := bank.DecodePatch(record)
			location := fmt.Sprintf("%s[%d]", tc.key, tc.offset)
			if patch != nil || err == nil || !strings.Contains(err.Error(), location) {
				t.Fatalf("expected error at %s and nil patch, got %v, %v", location, patch, err)
			}
		})
	}
}

func TestSystemEQBlock(t *testing.T) {
	src := sample()
	system := map[string][]string{}
	for _, suffix := range []string{"", "_A", "_B"} {
		system[eq.SystemKey+suffix] = src[eq.PatchKey+suffix]
	}
	system[eq.SystemKey][0] = "00"
	b, err := eq.DecodeSystem(system)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Set(eq.A, eq.LowGain, 5); err != nil {
		t.Fatal(err)
	}
	before := b
	if err := b.SetLinked(true); err != nil {
		t.Fatal(err)
	}
	if got, _ := before.Value(eq.B, eq.LowGain); got != 0 {
		t.Fatal("block copy shares data")
	}
	if err := b.EncodeSystemInto(system); err != nil {
		t.Fatal(err)
	}
	if system[eq.SystemKey+"_B"][2] != "19" {
		t.Fatal(system)
	}
	system[eq.SystemKey][0] = "00"
	delete(system, eq.SystemKey+"_B")
	if err := b.EncodeSystemInto(system); err == nil || system[eq.SystemKey][0] != "00" {
		t.Fatal("incomplete destination accepted or modified")
	}
}

func TestPatchRejectsShortBlocks(t *testing.T) {
	for _, key := range []string{expression.Key, ambience.Key, cabinet.KeyA, cabinet.KeyB, cabinet.Key, noisesuppressor.Key, amp.Key, eq.PatchKey, eq.PatchKey + "_A", eq.PatchKey + "_B", sendreturn.Key} {
		record := sample()
		record[key] = record[key][:len(record[key])-1]
		if _, err := bank.DecodePatch(record); err == nil {
			t.Fatal(key)
		}
	}
}

func TestCabinetAndEQLinksAreIndependent(t *testing.T) {
	for _, cabLinked := range []bool{false, true} {
		for _, eqLinked := range []bool{false, true} {
			record := sample()
			record[cabinet.Key][0] = "00"
			record[eq.PatchKey][0] = "00"
			patch, err := bank.DecodePatch(record)
			if err != nil {
				t.Fatal(err)
			}
			patch.Cabinet().SetLinked(cabLinked)
			if err := patch.EQ().SetLinked(eqLinked); err != nil {
				t.Fatal(err)
			}
			if err := patch.Cabinet().SetDirectMix(cabinet.B, 37); err != nil {
				t.Fatal(err)
			}
			if err := patch.EQ().SetEnabled(eq.B, true); err != nil {
				t.Fatal(err)
			}
			out, err := patch.Encode()
			if err != nil {
				t.Fatal(err)
			}
			again, err := bank.DecodePatch(out)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := again.Cabinet().Linked(); err != nil || got != cabLinked {
				t.Fatal("cabinet link", got, err)
			}
			if got, err := again.EQ().Linked(); err != nil || got != eqLinked {
				t.Fatal("EQ link", got, err)
			}
			wantA := uint8(0)
			if cabLinked {
				wantA = 37
			}
			if got, err := again.Cabinet().DirectMix(cabinet.A); err != nil || got != wantA {
				t.Fatal("cabinet A", got, err)
			}
			if got, err := again.Cabinet().DirectMix(cabinet.B); err != nil || got != 37 {
				t.Fatal("cabinet B", got, err)
			}
			if got, err := again.EQ().Enabled(eq.A); err != nil || got != eqLinked {
				t.Fatal("EQ A", got, err)
			}
			if got, err := again.EQ().Enabled(eq.B); err != nil || !got {
				t.Fatal("EQ B", got, err)
			}
		}
	}
}
