package backup

import (
	"fmt"

	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
)

func (f *File) checkImpulseResponseSlot(slot int) error {
	if slot < 1 || slot > ImpulseResponse.SlotCount || (f.ImpulseResponseData != nil && slot > len(f.ImpulseResponseData)) {
		return fmt.Errorf("unavailable user impulse response slot %d", slot)
	}
	return nil
}

// ImportImpulseResponseCoefficients replaces the user IR at the one-based slot
// number using little-endian coefficient words. The slot keeps any unrecognized
// fields from its previous entry.
func (f *File) ImportImpulseResponseCoefficients(slot int, name, filename string, coefficients []byte) error {
	if err := f.checkImpulseResponseSlot(slot); err != nil {
		return err
	}
	entry, err := ImpulseResponse.NewSlotFromCoefficients(name, filename, coefficients)
	if err != nil {
		return err
	}
	f.replaceImpulseResponse(slot, entry)
	return nil
}

// ImportWAV replaces the user IR at the one-based slot number after conversion
// succeeds. Channel 0 selects mono or stereo left, and channel 1 selects stereo
// right. The backup keeps its IR order and patch references, so patches that
// select this slot will use the replacement. See [ImpulseResponse.PrepareWAV]
// for the naming rules.
func (f *File) ImportWAV(slot int, filename string, data []byte, channel int) error {
	if err := f.checkImpulseResponseSlot(slot); err != nil {
		return err
	}
	entry, err := ImpulseResponse.NewSlotFromWAV(filename, data, channel)
	if err != nil {
		return err
	}
	f.replaceImpulseResponse(slot, entry)
	return nil
}

func (f *File) replaceImpulseResponse(slot int, entry ImpulseResponse.Slot) {
	if f.ImpulseResponseData == nil {
		f.ImpulseResponseData = make([]ImpulseResponse.Slot, ImpulseResponse.SlotCount)
	}
	for k, v := range f.ImpulseResponseData[slot-1] {
		if _, replaced := entry[k]; !replaced {
			entry[k] = v
		}
	}
	f.ImpulseResponseData[slot-1] = entry
}

// SwapImpulseResponseSlots exchanges the contents of two one-based user IR
// slots. Either slot can be empty. Patch selections, favorites, and the IR
// order keep their current slot references. A patch that selects either slot
// will see the new contents at the same slot number.
func (f *File) SwapImpulseResponseSlots(first, second int) error {
	if err := f.checkImpulseResponseSlot(first); err != nil {
		return err
	}
	if err := f.checkImpulseResponseSlot(second); err != nil {
		return err
	}
	if f.ImpulseResponseData != nil {
		f.ImpulseResponseData[first-1], f.ImpulseResponseData[second-1] = f.ImpulseResponseData[second-1], f.ImpulseResponseData[first-1]
	}
	return nil
}
