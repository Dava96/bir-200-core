package amp_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/amp"
)

func fixture(t *testing.T) (*amp.Editor, []string) {
	t.Helper()
	block := strings.Fields("01 37 31 3D 38 47 01 00 32 ab")
	e, err := amp.OpenPatch(map[string][]string{amp.PatchKey: block})
	if err != nil {
		t.Fatal(err)
	}
	return e, block
}

func TestOffsetsAndRanges(t *testing.T) {
	cases := []struct {
		p     amp.Parameter
		max   int
		token string
	}{
		{amp.ModelType, 11, "0B"}, {amp.Gain, 120, "78"}, {amp.Level, 100, "64"},
		{amp.Bass, 100, "64"}, {amp.Middle, 100, "64"}, {amp.Treble, 100, "64"},
		{amp.GainSwitch, 2, "02"}, {amp.SoloSwitch, 1, "01"}, {amp.SoloLevel, 100, "64"},
	}
	for index, c := range cases {
		e, block := fixture(t)
		for _, v := range []int{0, c.max} {
			want := slices.Clone(block)
			want[index] = "00"
			if v == c.max {
				want[index] = c.token
			}
			if err := e.Set(c.p, v); err != nil {
				t.Fatal(err)
			}
			if got, err := e.Value(c.p); got != v || err != nil || !slices.Equal(block, want) {
				t.Fatalf("offset %d: got %d, %v, block %v", index, got, err, block)
			}
		}
		before := slices.Clone(block)
		for _, v := range []int{-1, c.max + 1} {
			if err := e.Set(c.p, v); err == nil || !slices.Equal(block, before) {
				t.Fatalf("offset %d accepted %d or mutated block", index, v)
			}
		}
	}
}

func TestUnknownAndMalformedFields(t *testing.T) {
	e, block := fixture(t)
	block[amp.ModelType] = "FE"
	block[amp.Level] = "XY"
	if _, err := e.Model(); err == nil {
		t.Fatal("accepted unknown model")
	}
	if _, err := e.Value(amp.Level); err == nil {
		t.Fatal("accepted malformed level")
	}
	want := slices.Clone(block)
	want[amp.SoloSwitch] = "01"
	if err := e.SetSoloEnabled(true); err != nil || !slices.Equal(block, want) {
		t.Fatal(block, err)
	}
	if enabled, err := e.SoloEnabled(); !enabled || err != nil {
		t.Fatal(enabled, err)
	}
	if err := e.Set(amp.Parameter(255), 0); err == nil {
		t.Fatal("accepted invalid offset")
	}
	for _, short := range [][]string{nil, block[:8]} {
		if _, err := amp.OpenPatch(map[string][]string{amp.PatchKey: short}); err == nil {
			t.Fatal("opened incomplete amp block")
		}
	}
}

func TestNamedSettings(t *testing.T) {
	e, block := fixture(t)
	if err := e.SetModel(amp.DiamondAmp); err != nil {
		t.Fatal(err)
	}
	if model, err := e.Model(); err != nil || model != amp.DiamondAmp || block[0] != "04" {
		t.Fatal(model, err, block)
	}
	if err := e.SetGainSetting(amp.GainHigh); err != nil {
		t.Fatal(err)
	}
	if setting, err := e.GainSetting(); err != nil || setting != amp.GainHigh || block[6] != "02" {
		t.Fatal(setting, err, block)
	}
}
