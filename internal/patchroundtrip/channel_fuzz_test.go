package patchroundtrip

import (
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/Dava96/bir-200-core/bank"
)

func FuzzCabinetChannelIsolation(f *testing.F) {
	fuzzChannelIsolation(f, "cabinet", []string{"selection", "micLevel", "directMix"})
}

func FuzzEQChannelIsolation(f *testing.F) {
	fuzzChannelIsolation(f, "eq", []string{"enabled", "lowGain", "lowMidFrequency", "highMidQ", "graphicLevel", "band0"})
}

func fuzzChannelIsolation(f *testing.F, domain string, fields []string) {
	f.Helper()
	file, err := Fixture(false)
	if err != nil {
		f.Fatal(err)
	}
	controls, err := controlsFor(domain, file)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(uint8(0), false, false, uint8(0), uint8(0))
	f.Add(uint8(1), true, false, uint8(1), uint8(1))
	f.Add(uint8(len(file.UserPatch)-1), true, true, uint8(len(fields)-1), uint8(0xff))

	f.Fuzz(func(t *testing.T, memory uint8, linked, channelB bool, field, choice uint8) {
		index := int(memory) % len(file.UserPatch)
		side := "a."
		if channelB {
			side = "b."
		}
		fieldID := fields[int(field)%len(fields)]
		testChannelEdit(t, index+1, domain, file.UserPatch[index], controls, side, fieldID, int(choice), linked, channelB)
	})
}

func testChannelEdit(t *testing.T, memory int, domain string, record bank.EncodedBlocks, controls []control, side, field string, choice int, linked, channelB bool) {
	t.Helper()
	input := maps.Clone(record)
	clonePatchBytes(input)
	patch, err := bank.DecodePatch(input)
	if err != nil {
		t.Fatal(err)
	}

	want := checkedEdit(t, memory, patch, record, findControl(t, controls, "linked"), switchValue(linked && !channelB))
	if domain == "eq" && field != "enabled" {
		graphic := field == "graphicLevel" || field == "band0"
		want = checkedEdit(t, memory, patch, want, findControl(t, controls, side+"graphic"), switchValue(graphic))
	}
	c := findControl(t, controls, side+field)
	want = checkedEdit(t, memory, patch, want, c, c.values[choice%len(c.values)])
	if channelB && linked {
		checkedEdit(t, memory, patch, want, findControl(t, controls, "linked"), 1)
	}
}

func clonePatchBytes(record bank.EncodedBlocks) {
	for key, values := range record {
		record[key] = slices.Clone(values)
	}
}

func switchValue(on bool) float64 {
	if on {
		return 1
	}
	return 0
}

func findControl(t *testing.T, controls []control, id string) control {
	t.Helper()
	index := slices.IndexFunc(controls, func(c control) bool { return c.id == id })
	if index < 0 {
		t.Fatalf("control %s missing from test matrix", id)
	}
	return controls[index]
}

func checkedEdit(t *testing.T, memory int, patch *bank.Patch, before bank.EncodedBlocks, c control, value float64) bank.EncodedBlocks {
	t.Helper()
	want, err := expectedRecord(before, []control{c}, map[string]float64{c.id: value})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.set(patch, value); err != nil {
		t.Fatalf("%s=%g: %v", c.id, value, err)
	}
	got, err := patch.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("after %s=%g: %v", c.id, value, mismatch(memory, want, got))
	}
	return want
}
