package cabinet_test

import (
	"github.com/Dava96/bir-200-core/cabinet"
	"slices"
	"testing"
)

func TestCabinetMain(t *testing.T) {
	block, err := cabinet.Decode([]string{"00", "01", "14"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := block.Linked(); err != nil || got {
		t.Fatal("link", got, err)
	}
	if got, err := block.OutputMode(); err != nil || got != cabinet.Stereo {
		t.Fatal("output mode", got, err)
	}
	if got, err := block.Adjust(); err != nil || got != 20 {
		t.Fatal("adjust", got, err)
	}

	block.SetLinked(true)
	if err := block.SetOutputMode(cabinet.MonoMix); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		value int
		hex   string
	}{{cabinet.MinAdjust, "00"}, {cabinet.MaxAdjust, "64"}} {
		if err := block.SetAdjust(tc.value); err != nil {
			t.Fatal(err)
		}
		out := []string{"", "", "", "extension"}
		if err := block.EncodeInto(out); err != nil || !slices.Equal(out, []string{"01", "00", tc.hex, "extension"}) {
			t.Fatal(out, err)
		}
	}
	before := block
	for _, value := range []int{cabinet.MinAdjust - 1, cabinet.MaxAdjust + 1, 256} {
		if err := block.SetAdjust(value); err == nil || block != before {
			t.Fatal("invalid adjust", value)
		}
	}
	if err := block.SetOutputMode(cabinet.Stereo + 1); err == nil || block != before {
		t.Fatal("invalid output mode")
	}
	out := []string{"original"}
	if err := block.EncodeInto(out); err == nil || out[0] != "original" {
		t.Fatal("short destination", out)
	}
}

func TestUnknownBytes(t *testing.T) {
	out := []string{"ff", "fe", "fd", "extension"}
	block, err := cabinet.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := block.Linked(); err == nil {
		t.Fatal("accepted unknown link")
	}
	if _, err := block.OutputMode(); err == nil {
		t.Fatal("accepted unknown mode")
	}
	if _, err := block.Adjust(); err == nil {
		t.Fatal("accepted unknown adjust")
	}
	block.SetLinked(false)
	if err := block.EncodeInto(out); err != nil || !slices.Equal(out, []string{"00", "fe", "fd", "extension"}) {
		t.Fatal(out, err)
	}
}
