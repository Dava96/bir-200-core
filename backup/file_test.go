package backup

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/cabinet"
	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/midi"
	"github.com/Dava96/bir-200-core/system"
)

func zeroes(n int) []string { return strings.Fields(strings.Repeat("00 ", n)) }
func TestTablesAndFileRoundTrip(t *testing.T) {
	f := File{
		System:               system.Settings{"SYSTEM%PREF": zeroes(7)},
		MIDI:                 midi.ProgramMap{midi.ProgramMapKey: zeroes(256)},
		CabinetFavorites:     cabinet.Favorites{cabinet.FavoritesKey: zeroes(337)},
		ImpulseResponseIndex: ImpulseResponse.IndexTable{ImpulseResponse.IndexKey: zeroes(128)},
		ImpulseResponseData:  make([]ImpulseResponse.Slot, 128),
		Device:               "IR-200", FormatRevision: "0000",
		extra: map[string]json.RawMessage{"future": json.RawMessage(`{"version":2}`)},
	}
	for program := 1; program <= 128; program++ {
		for _, v := range []int{0, 128} {
			if err := f.MIDI.SetDestination(program, v); err != nil {
				t.Fatal(err)
			}
			if got, err := f.MIDI.Destination(program); err != nil || int(got) != v {
				t.Fatal(program, got, err)
			}
		}
		for _, v := range []int{-1, 129} {
			if f.MIDI.SetDestination(program, v) == nil {
				t.Fatal(v)
			}
		}
	}
	for _, n := range []int{0, 129} {
		if f.MIDI.SetDestination(n, 1) == nil {
			t.Fatal(n)
		}
	}
	for pos := 0; pos < 337; pos++ {
		for _, v := range []bool{false, true} {
			if err := f.CabinetFavorites.SetFavorite(pos, v); err != nil {
				t.Fatal(err)
			}
			if got, err := f.CabinetFavorites.Favorite(pos); err != nil || got != v {
				t.Fatal(pos, got, err)
			}
		}
	}
	for _, n := range []int{-1, 337} {
		if f.CabinetFavorites.SetFavorite(n, true) == nil {
			t.Fatal(n)
		}
	}
	var order ImpulseResponse.Order
	for rotation := range ImpulseResponse.SlotCount {
		for i := range order {
			order[i] = uint8((i + rotation) % ImpulseResponse.SlotCount)
		}
		if err := f.ImpulseResponseIndex.SetOrder(order); err != nil {
			t.Fatal(err)
		}
		if got, err := f.ImpulseResponseIndex.Order(); err != nil || got != order {
			t.Fatal(got, err)
		}
	}
	bad := order
	bad[0] = 128
	if f.ImpulseResponseIndex.SetOrder(bad) == nil {
		t.Fatal("accepted index 128")
	}
	bad[0] = bad[1]
	if f.ImpulseResponseIndex.SetOrder(bad) == nil {
		t.Fatal("accepted duplicate")
	}
	if err := f.System.Set(system.AutoOff, system.AutoOffTwentyMinutes); err != nil {
		t.Fatal(err)
	}
	data, err := f.Encode()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(&f, parsed) {
		t.Fatal("backup changed during round trip")
	}
	if parsed.MIDI[midi.ProgramMapKey][254] != "08" || parsed.System["SYSTEM%PREF"][0] != "02" {
		t.Fatal("incorrect wire encoding")
	}
	parsed.MIDI[midi.ProgramMapKey][0] = "10"
	if _, err := parsed.MIDI.Destination(1); err == nil {
		t.Fatal("invalid nibble")
	}
	parsed.CabinetFavorites[cabinet.FavoritesKey][0] = "02"
	if _, err := parsed.CabinetFavorites.Favorite(0); err == nil {
		t.Fatal("invalid favorite")
	}
}
func TestImpulseResponseSlotBoundaries(t *testing.T) {
	n, _ := json.Marshal(zeroes(32))
	f, _ := json.Marshal(zeroes(260))
	slot := ImpulseResponse.Slot{ImpulseResponse.NameKey: n, ImpulseResponse.FilenameKey: f, ImpulseResponse.CoefficientsKey: json.RawMessage(strconv.Quote("00ff"))}
	for _, v := range []string{"", strings.Repeat("X", 32)} {
		if err := slot.SetName(v); err != nil {
			t.Fatal(err)
		}
		if got, err := slot.Name(); err != nil || got != v {
			t.Fatal(got, err)
		}
	}
	for _, v := range []string{strings.Repeat("X", 33), "é"} {
		if slot.SetName(v) == nil {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"", "X", strings.Repeat("X", 127), strings.Repeat("é", 64)} {
		if err := slot.SetFilename(v); err != nil {
			t.Fatal(err)
		}
		if got, err := slot.Filename(); err != nil || got != v {
			t.Fatal(got, err)
		}
	}
	before := bytes.Clone(slot[ImpulseResponse.FilenameKey])
	if slot.SetFilename(strings.Repeat("a", 129)) == nil || !bytes.Equal(before, slot[ImpulseResponse.FilenameKey]) {
		t.Fatal("oversize filename accepted")
	}
	var encoded []string
	if err := json.Unmarshal(before, &encoded); err != nil {
		t.Fatal(err)
	}
	if strings.Join(encoded[:4], "") != "00000800" {
		t.Fatal(encoded[:4])
	}
	encoded[3] = "01"
	slot[ImpulseResponse.FilenameKey], _ = json.Marshal(encoded)
	if _, err := slot.Filename(); err == nil {
		t.Fatal("accepted 129-byte length")
	}
	if got, err := slot.EncryptedCoefficients(); err != nil || got != "00ff" {
		t.Fatal(got, err)
	}
}

func TestLegacySectionsAndUnknownData(t *testing.T) {
	input := []byte(`{"system":{"SYSTEM%PREF":["01","08","00","00","00","00","00","aa"]},"userPatch":[],"formatRev":"0000","device":"IR-200","future":{"x":7}}`)
	var f File
	if err := json.Unmarshal(input, &f); err != nil {
		t.Fatal(err)
	}
	if err := f.System.Set(system.AutoOff, 2); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(encoded, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(bytes.Replace(input, []byte(`"01"`), []byte(`"02"`), 1), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("unexpected file after edit: %s", encoded)
	}
}

func TestDecodeLegacyJSONValues(t *testing.T) {
	input := []byte("{\"device\":\"first\",\"device\":\"IR-\xff\",\"system\":{\"x\":[\"01\"],\"x\":[\"02\"]},\"formatRev\":\"0000\",\"userPatch\":[],\"irData\":[null]}")
	f, err := Decode(input)
	if err != nil {
		t.Fatal(err)
	}
	if f.Device != "IR-\uFFFD" || !reflect.DeepEqual(f.System["x"], []string{"02"}) || len(f.ImpulseResponseData) != 1 || f.ImpulseResponseData[0] != nil {
		t.Fatalf("legacy values changed: %+v", f)
	}
}

func TestFailedDecodePreservesReceiver(t *testing.T) {
	f := File{Device: "IR-200"}
	for _, input := range []string{`{"device":"changed","userPatch":[],`, `{"device":"changed","system":{},"userPatch":7,"formatRev":"0000"}`} {
		if err := f.UnmarshalJSON([]byte(input)); err == nil || !reflect.DeepEqual(f, File{Device: "IR-200"}) {
			t.Fatal("failed decode changed the file", err)
		}
	}
}

func TestDecodeOwnsUnknownSectionsAndUsesLastTopLevelValue(t *testing.T) {
	data := []byte(`{"device":123,"device":"IR-200","formatRev":null,"system":{},"userPatch":[],"future":false,"future": { "keep": [1, 2] }}`)
	f, err := Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	clear(data)
	if f.Device != "IR-200" || string(f.extra["future"]) != `{ "keep": [1, 2] }` {
		t.Fatalf("unexpected decoded file: %+v", f)
	}
}

func TestDecodeRejectsTrailingData(t *testing.T) {
	const valid = `{"device":"IR-200","formatRev":"0000","system":{},"userPatch":[]}`
	if _, err := Decode([]byte(valid + " \r\n\t")); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{" {}", " invalid", "\u00a0"} {
		if _, err := Decode([]byte(valid + suffix)); err == nil {
			t.Fatalf("accepted trailing data %q", suffix)
		}
	}
}
