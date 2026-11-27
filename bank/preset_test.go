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
		amp.Key:      strings.Fields("01 37 31 3D 38 47 01 00 32"),
		eq.PresetKey: {"01"}, eq.PresetKey + "_A": channel, eq.PresetKey + "_B": slices.Clone(channel),
		sendreturn.Key:   strings.Fields("00 00 06 04 06 04 00 00"),
		"PATCH%UNMAPPED": {"X", "01"},
	}
}

func TestCompactPreset(t *testing.T) {
	record, want := sample(), sample()
	p, err := bank.DecodePreset(record)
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
	want[amp.Key][0] = "0B"
	for _, side := range []alb.BlockKey{"_A", "_B"} {
		want[eq.PresetKey+side][8] = "1D"
	}
	want[sendreturn.Key][2], want[sendreturn.Key][3] = "09", "06"
	got, err := p.Encode()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	for _, v := range got {
		clear(v)
	}
	got, err = p.Encode()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("output aliases preset", err)
	}
}

func TestPresetPreservesUnknownValues(t *testing.T) {
	record := sample()
	record[amp.Key][0] = "fe"
	record[eq.PresetKey][0] = "00"
	record[eq.PresetKey+"_A"][eq.Mode] = "FE"
	record[eq.PresetKey+"_B"] = append(record[eq.PresetKey+"_B"], "extension")
	record[sendreturn.Key] = append(record[sendreturn.Key], "")
	p, err := bank.DecodePreset(record)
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
	record[eq.PresetKey+"_B"][eq.LowGain] = "16"
	record[sendreturn.Key][0] = "01"
	got, err := p.Encode()
	if err != nil || !reflect.DeepEqual(record, got) {
		t.Fatal(got, err)
	}
}

func TestDecodePresetRejectsMalformedHex(t *testing.T) {
	for _, tc := range []struct {
		key    alb.BlockKey
		offset int
	}{
		{amp.Key, 5}, {eq.PresetKey, 0}, {eq.PresetKey + "_A", 21}, {eq.PresetKey + "_B", 1}, {sendreturn.Key, 6},
	} {
		t.Run(string(tc.key), func(t *testing.T) {
			record := sample()
			record[tc.key][tc.offset] = "XY"
			preset, err := bank.DecodePreset(record)
			location := fmt.Sprintf("%s[%d]", tc.key, tc.offset)
			if preset != nil || err == nil || !strings.Contains(err.Error(), location) {
				t.Fatalf("expected error at %s and nil preset, got %v, %v", location, preset, err)
			}
		})
	}
}

func TestSystemEQBlock(t *testing.T) {
	src := sample()
	system := map[alb.BlockKey][]string{}
	for _, suffix := range []alb.BlockKey{"", "_A", "_B"} {
		system[eq.SystemKey+suffix] = src[eq.PresetKey+suffix]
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
	if err := b.EncodeSystem(system); err != nil {
		t.Fatal(err)
	}
	if system[eq.SystemKey+"_B"][2] != "19" {
		t.Fatal(system)
	}
	system[eq.SystemKey][0] = "00"
	delete(system, eq.SystemKey+"_B")
	if err := b.EncodeSystem(system); err == nil || system[eq.SystemKey][0] != "00" {
		t.Fatal("incomplete destination accepted or modified")
	}
}

func TestPresetRejectsShortBlocks(t *testing.T) {
	for _, key := range []alb.BlockKey{amp.Key, eq.PresetKey, eq.PresetKey + "_A", eq.PresetKey + "_B", sendreturn.Key} {
		record := sample()
		record[key] = record[key][:len(record[key])-1]
		if _, err := bank.DecodePreset(record); err == nil {
			t.Fatal(key)
		}
	}
}
