package backup

import (
	"fmt"

	"github.com/Dava96/bir-200-core/ir"
)

func (f *File) checkIRSlot(slot int) error {
	if slot < 1 || slot > ir.SlotCount || (f.IRData != nil && slot > len(f.IRData)) {
		return fmt.Errorf("unavailable user IR slot %d", slot)
	}
	return nil
}

func (f *File) ImportIRCoefficients(slot int, name, filename string, coefficients []byte) error {
	if err := f.checkIRSlot(slot); err != nil {
		return err
	}
	entry, err := ir.NewSlotFromCoefficients(name, filename, coefficients)
	if err != nil {
		return err
	}
	f.replaceIR(slot, entry)
	return nil
}

func (f *File) ImportWAV(slot int, filename string, data []byte, channel int) error {
	if err := f.checkIRSlot(slot); err != nil {
		return err
	}
	entry, err := ir.NewSlotFromWAV(filename, data, channel)
	if err != nil {
		return err
	}
	f.replaceIR(slot, entry)
	return nil
}

func (f *File) replaceIR(slot int, entry ir.Slot) {
	if f.IRData == nil {
		f.IRData = make([]ir.Slot, ir.SlotCount)
	}
	for k, v := range f.IRData[slot-1] {
		if _, replaced := entry[k]; !replaced {
			entry[k] = v
		}
	}
	f.IRData[slot-1] = entry
}
func (f *File) SwapIRSlots(first, second int) error {
	if err := f.checkIRSlot(first); err != nil {
		return err
	}
	if err := f.checkIRSlot(second); err != nil {
		return err
	}
	if f.IRData != nil {
		f.IRData[first-1], f.IRData[second-1] = f.IRData[second-1], f.IRData[first-1]
	}
	return nil
}
