package backup

import (
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/bank"
)

// BundlePatch adds the configured user IRs from f to patch. It returns an error
// if the patch has no active user IR, or if an active slot is empty or unreadable.
// A linked cabinet uses channel A's selection. Shared slots are included once.
func (f *File) BundlePatch(patch *bank.Patch) (*PatchBundle, error) {
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	slots, err := patch.Cabinet().ActiveUserIRSlots()
	if err != nil {
		return nil, err
	}
	record, err := patch.Encode()
	if err != nil {
		return nil, err
	}
	bundle := &PatchBundle{Version: patchBundleVersion, Patch: record}
	for _, slot := range slots {
		if slot == 0 || slices.ContainsFunc(bundle.UserIRs, func(ir BundledIR) bool { return ir.Slot == slot }) {
			continue
		}
		entry, err := f.readBundledIR(slot)
		if err != nil {
			return nil, fmt.Errorf("user IR slot %d: %w", slot, err)
		}
		bundle.UserIRs = append(bundle.UserIRs, entry)
	}
	if len(bundle.UserIRs) == 0 {
		return nil, fmt.Errorf("the patch has no active user IR")
	}
	return bundle, nil
}

func (f *File) readBundledIR(slot int) (BundledIR, error) {
	if slot > len(f.ImpulseResponseData) || f.ImpulseResponseData[slot-1] == nil {
		return BundledIR{}, fmt.Errorf("slot is empty")
	}
	entry := f.ImpulseResponseData[slot-1]
	name, err := entry.Name()
	if err != nil {
		return BundledIR{}, err
	}
	filename, err := entry.Filename()
	if err != nil {
		return BundledIR{}, err
	}
	coefficients, err := entry.Coefficients()
	if err != nil {
		return BundledIR{}, err
	}
	if filename == "" {
		return BundledIR{}, fmt.Errorf("slot has no source filename")
	}
	return BundledIR{slot, name, filename, coefficients}, nil
}
