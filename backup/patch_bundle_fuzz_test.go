package backup_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/ir"
)

func FuzzDecodePatchBundle(f *testing.F) {
	const slot = 7
	patch, err := bank.FactoryPatch(1)
	if err != nil {
		f.Fatal(err)
	}
	patch.Cabinet().SetLinked(true)
	selectBundleIR(f, patch, cabinet.A, slot)
	source := backup.File{ImpulseResponseData: make([]ir.Slot, ir.SlotCount)}
	source.ImpulseResponseData[slot-1] = bundleTestIR(f, "Bundle IR", 1)
	bundle, err := source.BundlePatch(patch)
	if err != nil {
		f.Fatal(err)
	}
	data, err := bundle.Encode()
	if err != nil {
		f.Fatal(err)
	}
	f.Add(data)
	bundle.UserIRs[0].Coefficients = []byte{1}
	corrupted, err := json.Marshal(bundle)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(corrupted)
	f.Add([]byte(`{}`))

	f.Fuzz(func(t *testing.T, data []byte) {
		bundle, err := backup.DecodePatchBundle(data)
		if err != nil {
			if bundle != nil {
				t.Fatal("rejected data returned a bundle")
			}
			return
		}
		encoded, err := bundle.Encode()
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := backup.DecodePatchBundle(encoded)
		if err != nil || !reflect.DeepEqual(bundle, decoded) {
			t.Fatalf("accepted bundle did not round trip: %v", err)
		}
	})
}
