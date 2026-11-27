package eq_test

import (
	"math"
	"reflect"
	"testing"

	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/eq"
)

func TestOffsetsAndUnits(t *testing.T) {
	// The expected bytes follow the parameter order in the channel block.
	cases := []struct {
		p         eq.Parameter
		value     float64
		hexString string
	}{
		{eq.Enabled, 1, "01"}, {eq.Mode, eq.Graphic, "01"}, {eq.LowGain, -20, "00"},
		{eq.HighGain, 20, "28"}, {eq.ParametricLevel, 1, "15"}, {eq.LowMidFrequency, float64(eq.Freq31Point5Hz), "02"},
		{eq.LowMidQ, float64(eq.QFactor0Point5), "00"}, {eq.LowMidGain, -1, "13"}, {eq.HighMidFrequency, float64(eq.Freq16000Hz), "1D"},
		{eq.HighMidQ, float64(eq.QFactor16), "05"}, {eq.HighMidGain, 2, "16"}, {eq.GraphicLevel, 3, "17"},
		{eq.Band31Hz5, 4, "18"}, {eq.Band63Hz, 5, "19"}, {eq.Band125Hz, 6, "1A"},
		{eq.Band250Hz, 7, "1B"}, {eq.Band500Hz, 8, "1C"}, {eq.Band1kHz, 9, "1D"},
		{eq.Band2kHz, 10, "1E"}, {eq.Band4kHz, 11, "1F"}, {eq.Band8kHz, 12, "20"}, {eq.Band16kHz, 13, "21"},
	}
	for _, key := range []alb.BlockKey{eq.PatchBlockKey, eq.SystemBlockKey} {
		data, block := decodeFixture(t, key)
		encode := block.Encode
		if key == eq.SystemBlockKey {
			encode = block.EncodeSystem
		}
		for offset, c := range cases {
			want := clone(data)
			want[key+"_B"][offset] = c.hexString
			if err := block.Set(eq.B, c.p, c.value); err != nil {
				t.Fatal(err)
			}
			if err := encode(data); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(data, want) {
				t.Fatalf("%s offset %d: unexpected edit", key, offset)
			}
			requireValue(t, block, eq.B, c.p, c.value)
		}
	}
}

func TestLinkTransitions(t *testing.T) {
	const key = eq.PatchBlockKey
	data := record(key)
	data[key+"_A"][1] = "FE"
	block, err := eq.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := block.Value(eq.A, eq.Mode); err == nil {
		t.Fatal("unknown mode interpreted")
	}
	if err := block.SetLinked(true); err != nil {
		t.Fatal(err)
	}
	if err := block.Encode(data); err != nil {
		t.Fatal(err)
	}
	if data[key][0] != "01" || data[key+"_B"][eq.Mode] != "FE" || data[key+"_B"][eq.Band16kHz+1] != "fb" {
		t.Fatal("incorrect link transition")
	}
	for _, ch := range []eq.Channel{eq.A, eq.B} {
		value := float64(ch) + 1
		if err := block.Set(ch, eq.LowGain, value); err != nil {
			t.Fatal(err)
		}
		for _, side := range []eq.Channel{eq.A, eq.B} {
			requireValue(t, &block, side, eq.LowGain, value)
		}
	}
	if err := block.SetLinked(false); err != nil {
		t.Fatal(err)
	}
	if err := block.Set(eq.B, eq.LowGain, -20); err != nil {
		t.Fatal(err)
	}
	if err := block.Encode(data); err != nil {
		t.Fatal(err)
	}
	if data[key+"_A"][2] != "16" || data[key+"_B"][2] != "00" {
		t.Fatal("unlink did not preserve independent edits")
	}
}

func TestInvalidEditsAreAtomic(t *testing.T) {
	const key = eq.PatchBlockKey
	data, block := decodeFixture(t, key)
	before := *block
	for _, c := range []struct {
		ch    eq.Channel
		p     eq.Parameter
		value float64
	}{
		{2, eq.Mode, 0}, {eq.A, math.MaxUint8, 0}, {eq.A, 22, 0}, {eq.A, eq.Mode, 2},
		{eq.B, eq.LowGain, 21}, {eq.B, eq.LowGain, -21}, {eq.A, eq.LowGain, 0.5},
		{eq.A, eq.HighGain, math.NaN()}, {eq.A, eq.HighMidQ, 3}, {eq.A, eq.HighMidFrequency, 440},
	} {
		if err := block.Set(c.ch, c.p, c.value); err == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
	if *block != before {
		t.Fatal("invalid edit changed data")
	}
	data[key][0] = "02"
	unknownLink, err := eq.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	original := unknownLink
	if err := unknownLink.Set(eq.A, eq.LowGain, 1); err == nil || unknownLink != original {
		t.Fatal("invalid link allowed edit")
	}
}

func TestEncodeValidatesAllLengthsBeforeWriting(t *testing.T) {
	for _, key := range []alb.BlockKey{eq.PatchBlockKey, eq.SystemBlockKey} {
		_, block := decodeFixture(t, key)
		encode := block.Encode
		if key == eq.SystemBlockKey {
			encode = block.EncodeSystem
		}
		for _, short := range []alb.BlockKey{key, key + "_A", key + "_B"} {
			dst := record(key)
			dst[key][0] = "01"
			dst[key+"_A"][eq.LowGain] = "28"
			dst[short] = nil
			before := clone(dst)
			if err := encode(dst); err == nil || !reflect.DeepEqual(dst, before) {
				t.Fatalf("incomplete %s accepted or modified", short)
			}
		}
	}
}
