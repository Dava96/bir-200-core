package expression_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/expression"
)

func TestIndependentRanges(t *testing.T) {
	src := strings.Fields("05 01 78 02 64 03 63 00 0F 01 00 0C 07 0C 08")
	b, err := expression.Decode(src)
	if err != nil {
		t.Fatal(err)
	}
	var edited expression.Block
	for _, tc := range []struct {
		fn              expression.Function
		min, max, limit int
	}{
		{expression.AmpGain, 1, 120, 120}, {expression.AmpLevel, 2, 100, 100}, {expression.SoloLevel, 3, 99, 100},
		{expression.SendLevel, 15, 16, 200}, {expression.ReturnLevel, 199, 200, 200},
	} {
		if limit, ok := tc.fn.EndpointLimit(); !ok || limit != tc.limit {
			t.Fatalf("function %d: got limit %d (%t), want %d", tc.fn, limit, ok, tc.limit)
		}
		for end, want := range map[expression.Endpoint]int{expression.Minimum: tc.min, expression.Maximum: tc.max} {
			if got, err := b.Value(tc.fn, end); err != nil || int(got) != want {
				t.Fatal(tc, end, got, err)
			}
			for _, v := range []int{0, tc.limit, want} {
				if err := edited.Set(tc.fn, end, v); err != nil {
					t.Fatal(err)
				}
			}
			before := edited
			for _, v := range []int{-1, tc.limit + 1, 256} {
				if err := edited.Set(tc.fn, end, v); err == nil || edited != before {
					t.Fatal("invalid edit", tc, end, v)
				}
			}
		}
	}
	for fn := expression.Off; fn <= expression.ReturnLevel; fn++ {
		if err := edited.SetFunction(fn); err != nil {
			t.Fatal(err)
		}
		if got, err := edited.Function(); err != nil || got != fn {
			t.Fatal(got, err)
		}
	}
	dst := make([]string, expression.BlockSize)
	if err := edited.EncodeInto(dst); err != nil || !slices.Equal(dst, src) {
		t.Fatal(dst, err)
	}
}

func TestInvalidFields(t *testing.T) {
	for _, fn := range []expression.Function{expression.Off, 255} {
		if limit, ok := fn.EndpointLimit(); ok {
			t.Errorf("function %d has unexpected limit %d", fn, limit)
		}
	}
	src := strings.Fields("ff 00 79 00 64 00 64 0d 00 10 00 00 00 0c 08 extra")
	b, err := expression.DecodeSystem(src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Function(); err == nil {
		t.Fatal("unknown function")
	}
	for _, tc := range []struct {
		fn  expression.Function
		end expression.Endpoint
	}{
		{expression.AmpGain, expression.Maximum}, {expression.SendLevel, expression.Minimum}, {expression.SendLevel, expression.Maximum},
		{expression.Off, expression.Minimum}, {255, expression.Minimum}, {expression.ReturnLevel, 2},
	} {
		if _, err := b.Value(tc.fn, tc.end); err == nil {
			t.Fatal("accepted invalid endpoint", tc)
		}
	}
	before := b
	for _, err := range []error{b.SetFunction(6), b.Set(expression.Off, expression.Minimum, 0), b.Set(expression.AmpGain, 2, 0)} {
		if err == nil || b != before {
			t.Fatal("invalid edit")
		}
	}
	want := slices.Clone(src)
	want[14] = "0F"
	if err := b.Set(expression.ReturnLevel, expression.Maximum, 15); err != nil {
		t.Fatal(err)
	}
	want[13] = "00"
	if err := b.EncodeSystemInto(src[:14]); err == nil {
		t.Fatal("short destination")
	}
	if err := b.EncodeSystemInto(src); err != nil || !slices.Equal(src, want) {
		t.Fatal(src, err)
	}
}

func TestSystemPreference(t *testing.T) {
	src := strings.Fields("ff 01 02 03 00 extra")
	for _, pref := range []expression.Preference{expression.System, expression.Memory} {
		if err := expression.SetPreference(src, pref); err != nil {
			t.Fatal(err)
		}
		if got, err := expression.ReadPreference(src); err != nil || got != pref {
			t.Fatal(got, err)
		}
	}
	if !slices.Equal(src, strings.Fields("ff 01 02 03 00 extra")) {
		t.Fatal(src)
	}
	for _, bad := range [][]string{nil, strings.Fields("00 00 00 00 ZZ"), strings.Fields("00 00 00 00 02")} {
		if _, err := expression.ReadPreference(bad); err == nil {
			t.Fatal(bad)
		}
	}
}
