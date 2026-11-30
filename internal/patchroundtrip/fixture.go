package patchroundtrip

import (
	_ "embed"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/ir/wav"
)

//go:embed testdata/FRESH.alb
var freshALB []byte

// Fixture decodes a fresh copy of the captured IR-200 backup.
// The cabinet matrix can add synthetic user IRs to cover every slot.
func Fixture(populatedSlots bool) (*backup.File, error) {
	file, err := backup.Decode(freshALB)
	if err != nil {
		return nil, err
	}
	if populatedSlots {
		if err := populateFixtureIRSlots(file.ImpulseResponseData); err != nil {
			return nil, err
		}
	}
	return file, nil
}

func populateFixtureIRSlots(slots []ir.Slot) error {
	slot, err := ir.NewSlotFromCoefficients("Fixture IR", "fixture.wav", make([]byte, wav.CoefficientWordCount*wav.CoefficientWordBytes))
	if err != nil {
		return err
	}
	for i := range slots {
		slots[i] = slot
	}
	return nil
}
