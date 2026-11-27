package bank_test

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/footswitch"
)

func TestMemoryAndSwitchEdits(t *testing.T) {
	record := sample()
	record[footswitch.OnboardUpKey] = strings.Fields("02 00 01 01 02 fe extension")
	p, err := bank.DecodePatch(record)
	if err != nil {
		t.Fatal(err)
	}
	if name, err := p.Name(); err != nil || name != "NATURAL 1" {
		t.Fatal(name, err)
	}
	if err := p.SetName("  A B"); err != nil {
		t.Fatal(err)
	}
	if err := p.SetInputSetting(bank.MaxInputSetting); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"12345678901234567", "café", "bad\n"} {
		if err := p.SetName(bad); err == nil {
			t.Fatal(bad)
		}
	}
	for _, bad := range []int{-1, 0, 11, 256} {
		if err := p.SetInputSetting(bad); err == nil {
			t.Fatal(bad)
		}
	}
	if got, err := p.InputSetting(); err != nil || got != 10 {
		t.Fatal(got, err)
	}
	sw := p.OnboardUp()
	if unsafe.Sizeof(*sw) != uintptr(footswitch.BlockSize) {
		t.Fatal("footswitch block size")
	}
	if got, err := sw.Function(); err != nil || got != footswitch.EQ {
		t.Fatal(got, err)
	}
	if got, err := sw.EQTarget(); err != nil || got != footswitch.BothChannels {
		t.Fatal(got, err)
	}
	if got, err := sw.SoloMode(); err != nil || got != footswitch.Moment {
		t.Fatal(got, err)
	}
	if got, err := sw.MemoryTarget(); err != nil || got != footswitch.Increment {
		t.Fatal(got, err)
	}
	if err := sw.SetFunction(footswitch.Memory); err != nil {
		t.Fatal(err)
	}
	target, err := footswitch.MemoryNumber(128)
	if err != nil {
		t.Fatal(err)
	}
	if err := sw.SetMemoryTarget(target); err != nil {
		t.Fatal(err)
	}
	if err := sw.SetSoloMode(footswitch.Toggle); err != nil {
		t.Fatal(err)
	}
	if err := sw.SetEQTarget(footswitch.ChannelB); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{sw.SetFunction(4), sw.SetMemoryTarget(130), sw.SetSoloMode(2), sw.SetEQTarget(3)} {
		if err == nil {
			t.Fatal("accepted unsupported value")
		}
	}
	record[footswitch.OnboardUpKey] = strings.Fields("00 08 01 00 01 fe extension")
	record[bank.NameKey] = strings.Fields("20 20 41 20 42 20 20 20 20 20 20 20 20 20 20 20")
	record[bank.InputKey] = []string{"0A"}
	out, err := p.Encode()
	if err != nil || !maps.EqualFunc(record, out, slices.Equal[[]string]) {
		t.Fatal(out, err)
	}
}

func TestMemoryPreservesUnknownBytes(t *testing.T) {
	record := sample()
	record[bank.NameKey][0] = "ff"
	record[bank.InputKey][0] = "fe"
	record[footswitch.ExternalCTL2Key] = strings.Fields("fe 10 00 ff fd fc extension")
	p, err := bank.DecodePatch(record)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Name(); err == nil {
		t.Fatal("invalid ASCII")
	}
	if _, err = p.InputSetting(); err == nil {
		t.Fatal("unknown input")
	}
	sw := p.ExternalCTL2()
	if _, err = sw.MemoryTarget(); err == nil {
		t.Fatal("invalid pair")
	}
	if err = sw.SetFunction(footswitch.SendReturn); err != nil {
		t.Fatal(err)
	}
	record[footswitch.ExternalCTL2Key][0] = "03"
	out, err := p.Encode()
	if err != nil || !maps.EqualFunc(record, out, slices.Equal[[]string]) {
		t.Fatal(out, err)
	}
}

func TestIndependentSwitchAssignments(t *testing.T) {
	for _, tc := range []struct {
		key     string
		control func(*bank.Patch) *footswitch.Block
	}{
		{"PATCH%CTRL_FSW_DOWN", (*bank.Patch).OnboardDown},
		{"PATCH%CTRL_FSW_UP", (*bank.Patch).OnboardUp},
		{"PATCH%CTRL_CTL1", (*bank.Patch).ExternalCTL1},
		{"PATCH%CTRL_CTL2", (*bank.Patch).ExternalCTL2},
	} {
		t.Run(tc.key, func(t *testing.T) {
			want := sample()
			patch, err := bank.DecodePatch(want)
			if err != nil {
				t.Fatal(err)
			}
			if err := tc.control(patch).SetFunction(footswitch.SendReturn); err != nil {
				t.Fatal(err)
			}
			want[tc.key][0] = "03"
			got, err := patch.Encode()
			if err != nil || !maps.EqualFunc(got, want, slices.Equal[[]string]) {
				t.Fatal(got, err)
			}
			decoded, err := bank.DecodePatch(got)
			if err != nil {
				t.Fatal(err)
			}
			if fn, err := tc.control(decoded).Function(); err != nil || fn != footswitch.SendReturn {
				t.Fatal(fn, err)
			}
		})
	}
}
