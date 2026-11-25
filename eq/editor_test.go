package eq_test

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/eq"
)

func record(key string) map[string][]string {
	a := strings.Fields("00 00 14 14 14 0E 01 14 17 01 14 14 14 14 14 14 14 14 14 14 14 14 fa")
	b := slices.Clone(a)
	b[22] = "fb"
	return map[string][]string{key: {"00", "fc"}, key + "_A": a, key + "_B": b, "unknown": {"ff"}}
}

func clone(record map[string][]string) map[string][]string {
	result := maps.Clone(record)
	for k, v := range result {
		result[k] = slices.Clone(v)
	}
	return result
}

func TestOffsetsAndUnits(t *testing.T) {
	// Independent expected ALB tokens, in the documented channel order.
	cases := []struct {
		p     eq.Parameter
		value float64
		token string
	}{
		{eq.Enabled, 1, "01"}, {eq.Mode, eq.Graphic, "01"}, {eq.LowGain, -20, "00"},
		{eq.HighGain, 20, "28"}, {eq.ParametricLevel, 1, "15"}, {eq.LowMidFrequency, 31.5, "02"},
		{eq.LowMidQ, 0.5, "00"}, {eq.LowMidGain, -1, "13"}, {eq.HighMidFrequency, 16000, "1D"},
		{eq.HighMidQ, 16, "05"}, {eq.HighMidGain, 2, "16"}, {eq.GraphicLevel, 3, "17"},
		{eq.Band31Hz5, 4, "18"}, {eq.Band63Hz, 5, "19"}, {eq.Band125Hz, 6, "1A"},
		{eq.Band250Hz, 7, "1B"}, {eq.Band500Hz, 8, "1C"}, {eq.Band1kHz, 9, "1D"},
		{eq.Band2kHz, 10, "1E"}, {eq.Band4kHz, 11, "1F"}, {eq.Band8kHz, 12, "20"}, {eq.Band16kHz, 13, "21"},
	}
	for _, key := range []string{"PATCH%EQ", "SYSTEM%EQ"} {
		data := record(key)
		open := eq.OpenPatch
		if key == "SYSTEM%EQ" {
			open = eq.OpenSystem
		}
		e, err := open(data)
		if err != nil {
			t.Fatal(err)
		}
		for offset, c := range cases {
			want := clone(data)
			want[key+"_B"][offset] = c.token
			if err := e.Set(eq.B, c.p, c.value); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(data, want) {
				t.Fatalf("%s offset %d: unexpected edit", key, offset)
			}
			got, err := e.Value(eq.B, c.p)
			if got != c.value || err != nil {
				t.Fatalf("%s offset %d: got %g, %v", key, offset, got, err)
			}
		}
	}
}

func TestLinkTransitions(t *testing.T) {
	const key = "PATCH%EQ"
	data := record(key)
	data[key+"_A"][1] = "FE"
	e, err := eq.OpenPatch(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.Value(eq.A, eq.Mode); err == nil {
		t.Fatal("unknown mode interpreted")
	}
	if err := e.SetLinked(true); err != nil {
		t.Fatal(err)
	}
	want := clone(data)
	if want[key][0] != "01" || want[key+"_B"][1] != "FE" || want[key+"_B"][22] != "fb" {
		t.Fatal("incorrect link transition")
	}
	for _, ch := range []eq.Channel{eq.A, eq.B} {
		value := float64(ch) + 1
		if err := e.Set(ch, eq.LowGain, value); err != nil {
			t.Fatal(err)
		}
		for _, side := range []eq.Channel{eq.A, eq.B} {
			if got, err := e.Value(side, eq.LowGain); err != nil || got != value {
				t.Fatal(got, err)
			}
		}
	}
	if err := e.SetLinked(false); err != nil {
		t.Fatal(err)
	}
	if err := e.Set(eq.B, eq.LowGain, -20); err != nil {
		t.Fatal(err)
	}
	if data[key+"_A"][2] != "16" || data[key+"_B"][2] != "00" {
		t.Fatal("unlink did not preserve independent edits")
	}
}

func TestInvalidEditsAreAtomic(t *testing.T) {
	const key = "PATCH%EQ"
	data := record(key)
	e, err := eq.OpenPatch(data)
	if err != nil {
		t.Fatal(err)
	}
	want := clone(data)
	for _, c := range []struct {
		ch    eq.Channel
		p     eq.Parameter
		value float64
	}{
		{2, eq.Mode, 0}, {eq.A, -1, 0}, {eq.A, 22, 0}, {eq.A, eq.Mode, 2},
		{eq.B, eq.LowGain, 21}, {eq.B, eq.LowGain, -21}, {eq.A, eq.LowGain, 0.5},
		{eq.A, eq.HighGain, math.NaN()}, {eq.A, eq.HighMidQ, 3}, {eq.A, eq.HighMidFrequency, 440},
	} {
		if err := e.Set(c.ch, c.p, c.value); err == nil {
			t.Fatalf("accepted %+v", c)
		}
	}
	if !reflect.DeepEqual(data, want) {
		t.Fatal("invalid edit changed data")
	}
	for _, token := range []string{"02", "XY", "1"} {
		data[key][0] = token
		want := clone(data)
		if err := e.Set(eq.A, eq.LowGain, 1); err == nil || !reflect.DeepEqual(data, want) {
			t.Fatal("invalid link allowed edit")
		}
	}
	for _, block := range []string{key, key + "_A", key + "_B"} {
		truncated := clone(data)
		truncated[block] = nil
		if _, err := eq.OpenPatch(truncated); err == nil {
			t.Fatalf("accepted missing %s", block)
		}
	}
}
