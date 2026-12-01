package backup

import (
	"bytes"
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/ir"
)

// PreparePatchBundle remaps the patch and bundled IRs to slots in f. It prefers
// IRs with identical coefficients, then unused empty slots. It returns the
// remapped bundle and the one-based slots that would be populated. It leaves f
// and bundle unchanged.
func (f *File) PreparePatchBundle(bundle *PatchBundle) (*PatchBundle, []int, error) {
	patch, refs, err := bundle.validate()
	if err != nil {
		return nil, nil, err
	}
	reserved := f.reservedBundleSlots()
	slots := f.bundleSlots()
	slots = slots[:min(len(slots), ir.SlotCount)]
	remapped := &PatchBundle{Version: patchBundleVersion}
	placements := make(map[int]int, len(bundle.UserIRs))
	var added []int
	for _, entry := range bundle.UserIRs {
		index := matchingBundleSlot(slots, entry)
		if index < 0 {
			index = emptyBundleSlot(slots, reserved, entry.Slot)
			if index < 0 {
				return nil, nil, fmt.Errorf("the backup has no free user IR slot for %q", entry.Name)
			}
			slots[index], err = ir.NewSlotFromCoefficients(entry.Name, entry.Filename, entry.Coefficients)
			if err != nil {
				return nil, nil, err
			}
			added = append(added, index+1)
		} else {
			name, nameErr := slots[index].Name()
			filename, filenameErr := slots[index].Filename()
			if nameErr == nil && filenameErr == nil && filename != "" {
				entry.Name, entry.Filename = name, filename
			}
		}
		placements[entry.Slot] = index + 1
		entry.Slot = index + 1
		if !slices.ContainsFunc(remapped.UserIRs, func(ir BundledIR) bool { return ir.Slot == entry.Slot }) {
			remapped.UserIRs = append(remapped.UserIRs, entry)
		}
	}
	for channel, slot := range refs {
		if slot == 0 {
			continue
		}
		selection, err := cabinet.UserImpulseResponse(placements[slot])
		if err != nil {
			return nil, nil, err
		}
		if err := patch.Cabinet().SetSelection(cabinet.Channel(channel), selection); err != nil {
			return nil, nil, err
		}
	}
	remapped.Patch, err = patch.Encode()
	return remapped, added, err
}

// ApplyPatchBundleIRs adds the IRs from a prepared bundle at their assigned
// slots. It leaves f unchanged if a slot is unavailable or occupied by a
// different IR. Identical existing IRs are kept with their current metadata.
// Use [File.SetPatch] separately to write the prepared patch to a memory.
func (f *File) ApplyPatchBundleIRs(bundle *PatchBundle) error {
	if _, _, err := bundle.validate(); err != nil {
		return err
	}
	slots := f.bundleSlots()
	reserved := f.reservedBundleSlots()
	for _, entry := range bundle.UserIRs {
		index := entry.Slot - 1
		if index >= len(slots) {
			return fmt.Errorf("user IR slot %d is unavailable", entry.Slot)
		}
		if slots[index] != nil {
			if !sameIR(slots[index], entry.Coefficients) {
				return fmt.Errorf("user IR slot %d already contains a different IR", entry.Slot)
			}
			continue
		}
		if reserved[index] {
			return fmt.Errorf("user IR slot %d is already referenced by a memory", entry.Slot)
		}
		populated, err := ir.NewSlotFromCoefficients(entry.Name, entry.Filename, entry.Coefficients)
		if err != nil {
			return err
		}
		slots[index] = populated
	}
	f.ImpulseResponseData = slots
	return nil
}

func (f *File) bundleSlots() []ir.Slot {
	if f.ImpulseResponseData == nil {
		return make([]ir.Slot, ir.SlotCount)
	}
	return slices.Clone(f.ImpulseResponseData)
}

func (f *File) reservedBundleSlots() [ir.SlotCount]bool {
	var reserved [ir.SlotCount]bool
	for _, record := range f.UserPatch {
		var block cabinet.Block
		if err := block.DecodeChannels(record); err != nil {
			continue
		}
		for _, channel := range []cabinet.Channel{cabinet.A, cabinet.B} {
			selection, err := block.Selection(channel)
			if slot := selection.UserIRSlot(); err == nil && slot != 0 {
				reserved[slot-1] = true
			}
		}
	}
	return reserved
}

func sameIR(slot ir.Slot, coefficients []byte) bool {
	if slot == nil {
		return false
	}
	existing, err := slot.Coefficients()
	return err == nil && bytes.Equal(existing, coefficients)
}

func matchingBundleSlot(slots []ir.Slot, entry BundledIR) int {
	index := entry.Slot - 1
	if index < len(slots) && sameIR(slots[index], entry.Coefficients) {
		return index
	}
	return slices.IndexFunc(slots, func(slot ir.Slot) bool { return sameIR(slot, entry.Coefficients) })
}

func emptyBundleSlot(slots []ir.Slot, reserved [ir.SlotCount]bool, preferred int) int {
	index := preferred - 1
	if index < len(slots) && slots[index] == nil && !reserved[index] {
		return index
	}
	for index, slot := range slots {
		if slot == nil && !reserved[index] {
			return index
		}
	}
	return -1
}
