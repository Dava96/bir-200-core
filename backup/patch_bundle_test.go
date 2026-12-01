package backup_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/ir/wav"
)

func TestPatchBundleUsesOnlyConfiguredActiveIRs(t *testing.T) {
	const slot = 7
	patch, err := bank.FactoryPatch(1)
	if err != nil {
		t.Fatal(err)
	}
	selectBundleIR(t, patch, cabinet.B, slot)
	patch.Cabinet().SetLinked(true)
	file := &backup.File{ImpulseResponseData: make([]ir.Slot, ir.SlotCount)}
	file.ImpulseResponseData[slot-1] = bundleTestIR(t, "Test IR", 1)
	if _, err := file.BundlePatch(patch); err == nil {
		t.Fatal("linked cabinet's inactive B IR made the patch eligible")
	}
	patch.Cabinet().SetLinked(false)
	if _, err := new(backup.File).BundlePatch(patch); err == nil {
		t.Fatal("empty selected IR slot made the patch eligible")
	}
	selectBundleIR(t, patch, cabinet.A, slot)
	bundle, err := file.BundlePatch(patch)
	if err != nil || len(bundle.UserIRs) != 1 || bundle.UserIRs[0].Slot != slot {
		t.Fatalf("expected one attachment for both channels: %v", err)
	}
	encoded, err := bundle.Encode()
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := backup.DecodePatchBundle(encoded)
	if err != nil || !reflect.DeepEqual(decoded, bundle) {
		t.Fatalf("bundle did not round trip: %v", err)
	}
	bundle.UserIRs[0].Coefficients = []byte{1}
	if _, err := bundle.Encode(); err == nil {
		t.Fatal("bundle accepted invalid coefficient length")
	}
}

func TestPatchBundleReusesMatchesAndFillsUnreferencedSlots(t *testing.T) {
	const (
		sourceA = 7
		sourceB = 8
		match   = 12
		free    = 2
	)
	patch, err := bank.FactoryPatch(1)
	if err != nil {
		t.Fatal(err)
	}
	patch.Cabinet().SetLinked(false)
	selectBundleIR(t, patch, cabinet.A, sourceA)
	selectBundleIR(t, patch, cabinet.B, sourceB)
	source := &backup.File{ImpulseResponseData: make([]ir.Slot, ir.SlotCount)}
	source.ImpulseResponseData[sourceA-1] = bundleTestIR(t, "IR A", 1)
	source.ImpulseResponseData[sourceB-1] = bundleTestIR(t, "IR B", 2)
	bundle, err := source.BundlePatch(patch)
	if err != nil {
		t.Fatal(err)
	}

	referenced, err := bank.FactoryPatch(2)
	if err != nil {
		t.Fatal(err)
	}
	selectBundleIR(t, referenced, cabinet.A, 1)
	record, err := referenced.Encode()
	if err != nil {
		t.Fatal(err)
	}
	dest := &backup.File{ImpulseResponseData: make([]ir.Slot, ir.SlotCount), UserPatch: []bank.EncodedBlocks{record}}
	dest.ImpulseResponseData[sourceA-1] = bundleTestIR(t, "Other A", 3)
	dest.ImpulseResponseData[sourceB-1] = bundleTestIR(t, "Other B", 4)
	dest.ImpulseResponseData[match-1] = bundleTestIR(t, "Existing match", 1)
	prepared, added, err := dest.PreparePatchBundle(bundle)
	if err != nil || !reflect.DeepEqual(added, []int{free}) || dest.ImpulseResponseData[free-1] != nil {
		t.Fatalf("unexpected plan %v: %v", added, err)
	}
	updated, err := bank.DecodeValidatedPatch(prepared.Patch)
	if err != nil {
		t.Fatal(err)
	}
	for channel, slot := range map[cabinet.Channel]int{cabinet.A: match, cabinet.B: free} {
		want, err := cabinet.UserImpulseResponse(slot)
		if err != nil {
			t.Fatal(err)
		}
		if actual, err := updated.Cabinet().Selection(channel); err != nil || actual != want {
			t.Fatalf("channel %d selection = %v, %v", channel, actual, err)
		}
	}
	original := dest.ImpulseResponseData
	if err := dest.ApplyPatchBundleIRs(prepared); err != nil {
		t.Fatal(err)
	}
	for index, slot := range original {
		if index != free-1 && !reflect.DeepEqual(slot, dest.ImpulseResponseData[index]) {
			t.Fatalf("slot %d changed", index+1)
		}
	}
	actual, err := dest.ImpulseResponseData[free-1].Coefficients()
	if err != nil || !bytes.Equal(actual, bundle.UserIRs[1].Coefficients) {
		t.Fatalf("wrong imported IR: %v", err)
	}
	dest.ImpulseResponseData[free-1] = dest.ImpulseResponseData[sourceB-1]
	before := dest.ImpulseResponseData[free-1]
	if err := dest.ApplyPatchBundleIRs(prepared); err == nil || !reflect.DeepEqual(before, dest.ImpulseResponseData[free-1]) {
		t.Fatal("conflicting prepared bundle overwrote a slot")
	}
	for i := range dest.ImpulseResponseData {
		if dest.ImpulseResponseData[i] == nil {
			dest.ImpulseResponseData[i] = before
		}
	}
	if _, _, err := dest.PreparePatchBundle(bundle); err == nil {
		t.Fatal("full backup accepted an unmatched IR")
	}
}

func selectBundleIR(t *testing.T, patch *bank.Patch, channel cabinet.Channel, slot int) {
	t.Helper()
	selection, err := cabinet.UserImpulseResponse(slot)
	if err == nil {
		err = patch.Cabinet().SetSelection(channel, selection)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func bundleTestIR(t *testing.T, name string, marker byte) ir.Slot {
	t.Helper()
	coefficients := make([]byte, wav.CoefficientWordCount*wav.CoefficientWordBytes)
	coefficients[0] = marker
	slot, err := ir.NewSlotFromCoefficients(name, "test-ir.wav", coefficients)
	if err != nil {
		t.Fatal(err)
	}
	return slot
}
