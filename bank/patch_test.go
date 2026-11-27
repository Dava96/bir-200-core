package bank_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

func sample() bank.EncodedBlocks {
	channel := strings.Fields("00 00 14 14 14 0E 01 14 17 01 14 14 14 14 14 14 14 14 14 14 14 14")
	return bank.EncodedBlocks{
		amp.PatchBlockKey: strings.Fields("01 37 31 3D 38 47 01 00 32"),
		eq.PatchBlockKey:  {"01"}, eq.PatchBlockKey + "_A": channel, eq.PatchBlockKey + "_B": slices.Clone(channel),
		sendreturn.PatchBlockKey: strings.Fields("00 00 06 04 06 04 00 00"),
		"PATCH%UNMAPPED":         {"X", "01"},
	}
}

func TestCompactPatch(t *testing.T) {
	record, want := sample(), sample()
	p, err := bank.DecodePatch(record)
	if err != nil {
		t.Fatal(err)
	}
	if size := unsafe.Sizeof(amp.Block{}); size != 9 {
		t.Fatal(size)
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
	want[amp.PatchBlockKey][0] = "0B"
	for _, side := range []alb.BlockKey{"_A", "_B"} {
		want[eq.PatchBlockKey+side][8] = "1D"
	}
	want[sendreturn.PatchBlockKey][2], want[sendreturn.PatchBlockKey][3] = "09", "06"
	got, err := p.Record()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	for _, v := range got {
		clear(v)
	}
	got, err = p.Record()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("output aliases patch", err)
	}
}

func TestPatchPreservesUnknownValues(t *testing.T) {
	record := sample()
	record[amp.PatchBlockKey][0] = "fe"
	record[eq.PatchBlockKey][0] = "00"
	record[eq.PatchBlockKey+"_A"][eq.Mode] = "FE"
	record[eq.PatchBlockKey+"_B"] = append(record[eq.PatchBlockKey+"_B"], "extension")
	record[sendreturn.PatchBlockKey] = append(record[sendreturn.PatchBlockKey], "")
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
	record[amp.PatchBlockKey][amp.Gain] = "78"
	record[eq.PatchBlockKey+"_B"][eq.LowGain] = "16"
	record[sendreturn.PatchBlockKey][0] = "01"
	got, err := p.Record()
	if err != nil || !reflect.DeepEqual(record, got) {
		t.Fatal(got, err)
	}
}

func TestDecodePatchRejectsMalformedHex(t *testing.T) {
	for _, tc := range []struct {
		key    alb.BlockKey
		offset int
	}{
		{amp.PatchBlockKey, 5}, {eq.PatchBlockKey, 0}, {eq.PatchBlockKey + "_A", 21}, {eq.PatchBlockKey + "_B", 1}, {sendreturn.PatchBlockKey, 6},
	} {
		t.Run(string(tc.key), func(t *testing.T) {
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
	system := map[alb.BlockKey][]string{}
	for _, suffix := range []alb.BlockKey{"", "_A", "_B"} {
		system[eq.SystemBlockKey+suffix] = src[eq.PatchBlockKey+suffix]
	}
	system[eq.SystemBlockKey][0] = "00"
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
	if err := b.EncodeSystem(system); err != nil {
		t.Fatal(err)
	}
	if system[eq.SystemBlockKey+"_B"][2] != "19" {
		t.Fatal(system)
	}
	system[eq.SystemBlockKey][0] = "00"
	delete(system, eq.SystemBlockKey+"_B")
	if err := b.EncodeSystem(system); err == nil || system[eq.SystemBlockKey][0] != "00" {
		t.Fatal("incomplete destination accepted or modified")
	}
}

func TestPatchRejectsShortBlocks(t *testing.T) {
	for _, key := range []alb.BlockKey{amp.PatchBlockKey, eq.PatchBlockKey, eq.PatchBlockKey + "_A", eq.PatchBlockKey + "_B", sendreturn.PatchBlockKey} {
		record := sample()
		record[key] = record[key][:len(record[key])-1]
		if _, err := bank.DecodePatch(record); err == nil {
			t.Fatal(key)
		}
	}
}
