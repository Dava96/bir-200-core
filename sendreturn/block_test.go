package sendreturn_test

import (
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/Dava96/bir-200-core/sendreturn"
)

func TestBlockSizeAndCopy(t *testing.T) {
	if size := unsafe.Sizeof(sendreturn.Block{}); size != 8 {
		t.Fatalf("Block occupies %d bytes", size)
	}
	hexStrings := strings.Fields("00 00 06 04 06 04 00 00")
	original, err := sendreturn.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	edited := original
	if err := edited.Set(sendreturn.SendLevel, 150); err != nil {
		t.Fatal(err)
	}
	if v, err := original.Value(sendreturn.SendLevel); err != nil || v != 100 {
		t.Fatal(v, err)
	}
	if err := edited.Encode(hexStrings); err != nil {
		t.Fatal(err)
	}
	if want := strings.Fields("00 00 09 06 06 04 00 00"); !slices.Equal(hexStrings, want) {
		t.Fatal(hexStrings)
	}
}

func TestBlockPreservesUnknownValues(t *testing.T) {
	hexStrings := strings.Fields("00 fe 00 10 06 04 00 00 extra")
	b, err := sendreturn.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.SignalMode(); err == nil {
		t.Fatal("accepted unknown signal mode")
	}
	if _, err := b.Value(sendreturn.SendLevel); err == nil {
		t.Fatal("accepted invalid nibble")
	}
	before := b
	if err := b.Set(sendreturn.ReturnLevel, 201); err == nil || b != before {
		t.Fatal("accepted invalid edit")
	}
	if err := b.SetPosition(sendreturn.PostEQ); err != nil {
		t.Fatal(err)
	}
	if err := b.Encode(hexStrings); err != nil {
		t.Fatal(err)
	}
	if want := strings.Fields("00 fe 00 10 06 04 00 01 extra"); !slices.Equal(hexStrings, want) {
		t.Fatal(hexStrings)
	}
}

func TestBlockConversionErrors(t *testing.T) {
	hexStrings := strings.Fields("01 03 XY 00 06 04 00 01")
	before := slices.Clone(hexStrings)
	for _, input := range [][]string{hexStrings, hexStrings[:7]} {
		if b, err := sendreturn.Decode(input); err == nil || b != (sendreturn.Block{}) {
			t.Fatal("accepted incomplete or malformed input")
		}
	}
	var b sendreturn.Block
	if err := b.Encode(hexStrings[:7]); err == nil || !slices.Equal(hexStrings, before) {
		t.Fatal("short write changed the record")
	}
	e, err := sendreturn.OpenPatch(map[string][]string{sendreturn.PatchKey: hexStrings})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	before[0] = "00"
	if !slices.Equal(hexStrings, before) {
		t.Fatal("edit changed unrelated data")
	}
}
