package backup_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/ir"
)

func TestPatchSetRoundTripAndValidation(t *testing.T) {
	const sourceSlot = 7
	portable := testPatchSetEntry(t, sourceSlot, 1)
	set := &backup.PatchSet{Patches: []backup.PatchSetEntry{{Patch: portable.Patch}, portable}}
	encoded, err := set.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := backup.DecodePatchSet(encoded)
	if err != nil || !reflect.DeepEqual(decoded, set) {
		t.Fatalf("patch set did not round trip: %v", err)
	}
	if decoded.Patches[0].PatchBundle() != nil || decoded.Patches[1].PatchBundle() == nil {
		t.Fatal("patch set did not preserve the attachment choice per entry")
	}
	for name, invalid := range map[string][]byte{
		"version":       bytes.Replace(encoded, []byte(`"version":1`), []byte(`"version":2`), 1),
		"empty":         []byte(`{"version":1,"patches":[]}`),
		"unknown":       []byte(`{"version":1,"patches":[],"other":1}`),
		"invalid patch": []byte(`{"version":1,"patches":[{"patch":{}}]}`),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := backup.DecodePatchSet(invalid); err == nil {
				t.Fatal("decoded an invalid patch set")
			}
		})
	}
	oversize := &backup.PatchSet{Patches: make([]backup.PatchSetEntry, assignment.MemoryCount+1)}
	if _, err := oversize.Encode(); err == nil {
		t.Fatal("encoded more patches than there are memories")
	}
	decoded.Patches[1].UserIRs[0].Coefficients = nil
	if _, err := decoded.Encode(); err == nil || !strings.Contains(err.Error(), "patch 2:") {
		t.Fatalf("invalid attachment was not attributed to its entry: %v", err)
	}
}

func TestPreparePatchSetReusesIRsWithoutMutatingDestination(t *testing.T) {
	const (
		sourceSlot = 7
		freeSlot   = 8
	)
	first := testPatchSetEntry(t, sourceSlot, 1)
	settingsOnly := backup.PatchSetEntry{Patch: first.Patch}
	set := &backup.PatchSet{Patches: []backup.PatchSetEntry{first, first, settingsOnly}}
	occupied := bundleTestIR(t, "Unrelated IR", 2)
	dest := &backup.File{ImpulseResponseData: make([]ir.Slot, ir.SlotCount)}
	for index := range dest.ImpulseResponseData {
		if slot := index + 1; slot != sourceSlot && slot != freeSlot {
			dest.ImpulseResponseData[index] = occupied
		}
	}
	planned, added, err := dest.PreparePatchSet(set)
	if err != nil || !reflect.DeepEqual(added, []int{freeSlot}) {
		t.Fatalf("expected one new IR at slot %d, got %v: %v", freeSlot, added, err)
	}
	for _, entry := range planned.Patches[:2] {
		patch, err := bank.DecodeValidatedPatch(entry.Patch)
		if err != nil {
			t.Fatal(err)
		}
		if slots, err := patch.Cabinet().ActiveUserIRSlots(); err != nil || slots[0] != freeSlot {
			t.Fatalf("expected a remapped slot, got %v: %v", slots, err)
		}
	}
	if !reflect.DeepEqual(planned.Patches[2], settingsOnly) || set.Patches[0].UserIRs[0].Slot != sourceSlot {
		t.Fatal("settings-only patch or source set changed")
	}
	if dest.ImpulseResponseData[freeSlot-1] != nil || dest.ImpulseResponseData[sourceSlot-1] != nil {
		t.Fatal("planning populated a destination slot")
	}
	set.Patches[1] = testPatchSetEntry(t, sourceSlot, 3)
	if plan, added, err := dest.PreparePatchSet(set); err == nil || plan != nil || added != nil {
		t.Fatalf("expected no partial plan when destination runs out of slots: %v", err)
	}
	if dest.ImpulseResponseData[freeSlot-1] != nil {
		t.Fatal("failed plan populated a destination slot")
	}
}

func testPatchSetEntry(t *testing.T, slot int, marker byte) backup.PatchSetEntry {
	t.Helper()
	patch, err := bank.FactoryPatch(1)
	if err != nil {
		t.Fatal(err)
	}
	selectBundleIR(t, patch, cabinet.A, slot)
	file := &backup.File{ImpulseResponseData: make([]ir.Slot, ir.SlotCount)}
	file.ImpulseResponseData[slot-1] = bundleTestIR(t, "Patch set IR", marker)
	bundle, err := file.BundlePatch(patch)
	if err != nil {
		t.Fatal(err)
	}
	return backup.PatchSetEntry{Patch: bundle.Patch, UserIRs: bundle.UserIRs}
}
