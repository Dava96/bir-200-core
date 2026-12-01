package bank_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/Dava96/bir-200-core/bank"
)

func FuzzDecodeValidatedPatch(f *testing.F) {
	original := factoryPatchRecord(f)
	for _, key := range slices.Sorted(maps.Keys(original)) {
		f.Add(key, uint8(0), original[key][0])
		f.Add(key, uint8(0), "FF")
	}
	f.Add(bank.InputKey, uint8(0), "")

	f.Fuzz(func(t *testing.T, key string, offset uint8, value string) {
		record := maps.Clone(original)
		if field := slices.Clone(original[key]); int(offset) < len(field) {
			field[offset] = value
			record[key] = field
		} else {
			record[key] = append(field, value)
		}

		patch, err := bank.DecodeValidatedPatch(record)
		if err != nil {
			if patch != nil {
				t.Fatal("rejected record returned a patch")
			}
			return
		}
		encoded, err := patch.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if !maps.EqualFunc(record, encoded, slices.Equal) {
			t.Fatal("accepted patch lost or changed encoded data")
		}
		if _, err := bank.DecodeValidatedPatch(encoded); err != nil {
			t.Fatalf("encoded patch did not validate: %v", err)
		}
	})
}
