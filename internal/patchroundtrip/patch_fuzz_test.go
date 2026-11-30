package patchroundtrip

import (
	"encoding/binary"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
)

const (
	fuzzEditSize        = 3
	fuzzEditsPerControl = 2
)

func FuzzAmplifierRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, "amp")
}

func FuzzNoiseSuppressorRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, "noise")
}

func FuzzSendReturnRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, "loop")
}

func FuzzCabinetRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, "cabinet")
}

func FuzzEQRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, "eq")
}

func FuzzAmbienceRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, "ambience")
}

func FuzzMixedPatchRoundTrip(f *testing.F) {
	fuzzPatchRoundTrip(f, Domains()...)
}

func fuzzPatchRoundTrip(f *testing.F, domains ...string) {
	f.Helper()
	hasCabinet := slices.Contains(domains, "cabinet")
	source, err := Fixture(hasCabinet)
	if err != nil {
		f.Fatal(err)
	}
	if hasCabinet {
		slots := source.ImpulseResponseData
		clear(slots[1 : len(slots)-1])
	}
	baseline, err := source.Encode()
	if err != nil {
		f.Fatal(err)
	}
	controls := fuzzDomainControls(f, source, domains)
	minimum := fuzzBoundaryEdits(controls, false)
	maximum := fuzzBoundaryEdits(controls, true)
	f.Add(uint8(0), minimum)
	f.Add(uint8(len(source.UserPatch)-1), maximum)
	f.Add(uint8(len(source.UserPatch)/2), slices.Concat(maximum, minimum))
	f.Fuzz(func(t *testing.T, memoryIndex uint8, edits []byte) {
		candidate, err := backup.Decode(baseline)
		if err != nil {
			t.Fatal(err)
		}
		memory := int(memoryIndex)%len(source.UserPatch) + 1
		assertFuzzALBRoundTrip(t, source, candidate, memory, controls, edits)
	})
}

func fuzzDomainControls(t testing.TB, source *backup.File, domains []string) []control {
	t.Helper()
	var controls []control
	for _, domain := range domains {
		fields, err := controlsFor(domain, source)
		if err != nil {
			t.Fatal(err)
		}
		controls = append(controls, fields...)
	}
	return controls
}

func fuzzBoundaryEdits(controls []control, maximum bool) []byte {
	edits := make([]byte, 0, len(controls)*fuzzEditSize)
	for index, c := range controls {
		choice := uint16(0)
		if maximum {
			choice = uint16(len(c.values) - 1)
		}
		edits = binary.LittleEndian.AppendUint16(append(edits, byte(index)), choice)
	}
	return edits
}

func assertFuzzALBRoundTrip(t *testing.T, source, candidate *backup.File, memory int, controls []control, edits []byte) {
	t.Helper()
	patch, err := candidate.Patch(memory)
	if err != nil {
		t.Fatal(err)
	}
	want := *source
	want.UserPatch = slices.Clone(source.UserPatch)
	want.UserPatch[memory-1] = applyFuzzEdits(t, patch, source.UserPatch[memory-1], controls, edits)

	if err := candidate.SetPatch(memory, patch); err != nil {
		t.Fatal(err)
	}
	reopened := reopen(t, candidate)
	if err := Compare(&want, reopened); err != nil {
		t.Fatal(err)
	}
	savedPatch, err := reopened.Patch(memory)
	if err != nil {
		t.Fatalf("reopen memory %03d: %v", memory, err)
	}
	if got := encodePatch(t, savedPatch); !reflect.DeepEqual(want.UserPatch[memory-1], got) {
		t.Fatal(mismatch(memory, want.UserPatch[memory-1], got))
	}
}

func applyFuzzEdits(t *testing.T, patch *bank.Patch, before bank.EncodedBlocks, controls []control, edits []byte) bank.EncodedBlocks {
	t.Helper()
	want := maps.Clone(before)
	count := min(len(edits)/fuzzEditSize, len(controls)*fuzzEditsPerControl)
	for i := range count {
		offset := i * fuzzEditSize
		edit := edits[offset : offset+fuzzEditSize]
		c := controls[int(edit[0])%len(controls)]
		choice := int(binary.LittleEndian.Uint16(edit[1:]))
		value := c.values[choice%len(c.values)]
		if err := c.set(patch, value); err != nil {
			t.Fatalf("%s control %s=%g: %v", c.block, c.id, value, err)
		}
		want[c.block] = encodeExpectedControl(want[c.block], c, value)
	}
	return want
}
