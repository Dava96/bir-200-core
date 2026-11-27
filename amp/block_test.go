package amp_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/amp"
)

func fixture(t *testing.T) (amp.Block, []string) {
	t.Helper()
	hexStrings := strings.Fields("01 37 31 3D 38 47 01 00 32 ab")
	block, err := amp.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	return block, hexStrings
}

func TestOffsetsAndRanges(t *testing.T) {
	cases := []struct {
		p         amp.Parameter
		max       int
		hexString string
	}{
		{amp.ModelType, 11, "0B"}, {amp.Gain, 120, "78"}, {amp.Level, 100, "64"},
		{amp.Bass, 100, "64"}, {amp.Middle, 100, "64"}, {amp.Treble, 100, "64"},
		{amp.GainSwitch, 2, "02"}, {amp.SoloSwitch, 1, "01"}, {amp.SoloLevel, 100, "64"},
	}
	for index, c := range cases {
		block, hexStrings := fixture(t)
		for _, v := range []int{0, c.max} {
			want := slices.Clone(hexStrings)
			want[index] = "00"
			if v == c.max {
				want[index] = c.hexString
			}
			if err := block.Set(c.p, v); err != nil {
				t.Fatal(err)
			}
			if err := block.EncodeInto(hexStrings); err != nil {
				t.Fatal(err)
			}
			if got, err := block.Value(c.p); got != v || err != nil || !slices.Equal(hexStrings, want) {
				t.Fatalf("offset %d: got %d, %v, block %v", index, got, err, hexStrings)
			}
		}
		before := block
		for _, v := range []int{-1, c.max + 1} {
			if err := block.Set(c.p, v); err == nil || block != before {
				t.Fatalf("offset %d accepted %d or mutated block", index, v)
			}
		}
	}
}

func TestUnknownAndMalformedFields(t *testing.T) {
	_, hexStrings := fixture(t)
	hexStrings[amp.ModelType] = "FE"
	hexStrings[amp.Level] = "XY"
	if _, err := amp.Decode(hexStrings); err == nil {
		t.Fatal("accepted malformed level")
	}
	hexStrings[amp.Level] = "32"
	block, err := amp.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(hexStrings)
	want[amp.SoloSwitch] = "01"
	if err := block.SetSoloEnabled(true); err != nil {
		t.Fatal(err)
	}
	if err := block.EncodeInto(hexStrings); err != nil || !slices.Equal(hexStrings, want) {
		t.Fatal(hexStrings, err)
	}
	if enabled, err := block.SoloEnabled(); !enabled || err != nil {
		t.Fatal(enabled, err)
	}
	if err := block.Set(amp.Parameter(255), 0); err == nil {
		t.Fatal("accepted invalid offset")
	}
	for _, short := range [][]string{nil, hexStrings[:8]} {
		if _, err := amp.Decode(short); err == nil {
			t.Fatal("opened incomplete amp block")
		}
	}
}
