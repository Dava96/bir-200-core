package bank_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/externalctl"
	"github.com/Dava96/bir-200-core/onboardfootswitch"
)

func TestDecodeValidatedPatchAcceptsFactoryPatches(t *testing.T) {
	for memory := 1; memory <= assignment.MemoryCount; memory++ {
		patch, err := bank.FactoryPatch(memory)
		if err != nil {
			t.Fatalf("factory memory %d: %v", memory, err)
		}
		record, err := patch.Encode()
		if err != nil {
			t.Fatalf("encode factory memory %d: %v", memory, err)
		}
		if _, err := bank.DecodeValidatedPatch(record); err != nil {
			t.Errorf("validate factory memory %d: %v", memory, err)
		}
	}
}

func TestDecodeValidatedPatchRejectsInvalidSettings(t *testing.T) {
	record := factoryPatchRecord(t)
	for key, values := range record {
		for offset := range values {
			if isReservedAssignmentByte(key, offset) {
				continue
			}
			t.Run(fmt.Sprintf("%s[%d]", key, offset), func(t *testing.T) {
				changed := maps.Clone(record)
				changed[key] = slices.Clone(values)
				changed[key][offset] = "FF"
				if _, err := bank.DecodePatch(changed); err != nil {
					t.Fatalf("backup decoder should preserve the bytes: %v", err)
				}
				patch, err := bank.DecodeValidatedPatch(changed)
				if patch != nil || err == nil || !strings.Contains(err.Error(), key) {
					t.Fatalf("want validation error for %s, got %v", key, err)
				}
			})
		}
	}
}

func TestDecodeValidatedPatchChecksOpaqueData(t *testing.T) {
	const extension = "PATCH%UNKNOWN"
	record := factoryPatchRecord(t)
	record[extension] = []string{"fE"}
	record[bank.NameKey] = append(record[bank.NameKey], "ab")
	patch, err := bank.DecodeValidatedPatch(record)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := patch.Encode()
	if err != nil || !maps.EqualFunc(record, encoded, slices.Equal) {
		t.Fatalf("opaque data changed on encode: %v", err)
	}

	cases := map[string]func(bank.EncodedBlocks){
		"missing name":   func(record bank.EncodedBlocks) { delete(record, bank.NameKey) },
		"truncated name": func(record bank.EncodedBlocks) { record[bank.NameKey] = []string{"20"} },
		"malformed tail": func(record bank.EncodedBlocks) {
			record[bank.NameKey] = append(slices.Clone(record[bank.NameKey]), "zz")
		},
		"malformed block": func(record bank.EncodedBlocks) { record[extension] = []string{"GG"} },
		"null block":      func(record bank.EncodedBlocks) { record[extension] = nil },
		"empty block key": func(record bank.EncodedBlocks) { record[""] = []string{"FE"} },
	}
	for name, modify := range cases {
		t.Run(name, func(t *testing.T) {
			changed := maps.Clone(record)
			modify(changed)
			if patch, err := bank.DecodeValidatedPatch(changed); patch != nil || err == nil {
				t.Fatal("accepted malformed record")
			}
		})
	}
}

func factoryPatchRecord(t *testing.T) bank.EncodedBlocks {
	t.Helper()
	patch, err := bank.FactoryPatch(1)
	if err != nil {
		t.Fatal(err)
	}
	record, err := patch.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return record
}

func isReservedAssignmentByte(key string, offset int) bool {
	switch key {
	case onboardfootswitch.DownKey, onboardfootswitch.UpKey, externalctl.CTL1Key, externalctl.CTL2Key:
		return offset == assignment.BlockSize-1
	default:
		return false
	}
}
