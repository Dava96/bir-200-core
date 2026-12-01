package backup

import (
	"bytes"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/ir"
)

const patchBundleVersion = 1

// MaxPatchBundleSize is the maximum encoded bundle size in bytes.
const MaxPatchBundleSize = 128 * 1024

// PatchBundle contains a patch and the IRs used by its active cabinet channels.
// Decode untrusted JSON with [DecodePatchBundle].
type PatchBundle struct {
	Version int                `json:"version"`
	Patch   bank.EncodedBlocks `json:"patch"`
	UserIRs []BundledIR        `json:"userIRs"`
}

// BundledIR carries the source slot number, metadata, and little-endian IR
// coefficient words. The slot number starts at 1.
type BundledIR struct {
	Slot         int    `json:"slot"`
	Name         string `json:"name"`
	Filename     string `json:"filename"`
	Coefficients []byte `json:"coefficients"`
}

type cabinetIR struct {
	channel cabinet.Channel
	slot    int
}

func patchUserIRs(patch *bank.Patch) ([]cabinetIR, error) {
	block := patch.Cabinet()
	linked, err := block.Linked()
	if err != nil {
		return nil, err
	}
	channels := []cabinet.Channel{cabinet.A}
	if !linked {
		channels = append(channels, cabinet.B)
	}
	var refs []cabinetIR
	for _, channel := range channels {
		selection, err := block.Selection(channel)
		if err != nil {
			return nil, err
		}
		if slot := userIRSlot(selection); slot != 0 {
			refs = append(refs, cabinetIR{channel, slot})
		}
	}
	return refs, nil
}

func userIRSlot(selection cabinet.Selection) int {
	if selection < cabinet.FirstUserImpulseResponse || selection > cabinet.LastUserImpulseResponse {
		return 0
	}
	return int(selection-cabinet.FirstUserImpulseResponse) + 1
}

// BundlePatch adds the configured user IRs from f to patch. It returns an error
// if the patch has no active user IR, or if an active slot is empty or unreadable.
// A linked cabinet uses channel A's selection. Shared slots are included once.
func (f *File) BundlePatch(patch *bank.Patch) (*PatchBundle, error) {
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	refs, err := patchUserIRs(patch)
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, fmt.Errorf("the patch has no active user IR")
	}
	record, err := patch.Encode()
	if err != nil {
		return nil, err
	}
	bundle := &PatchBundle{Version: patchBundleVersion, Patch: record}
	for _, ref := range refs {
		if slices.ContainsFunc(bundle.UserIRs, func(ir BundledIR) bool { return ir.Slot == ref.slot }) {
			continue
		}
		entry, err := f.readBundledIR(ref.slot)
		if err != nil {
			return nil, fmt.Errorf("user IR slot %d: %w", ref.slot, err)
		}
		bundle.UserIRs = append(bundle.UserIRs, entry)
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

// DecodePatchBundle reads and validates the JSON for a portable patch and its
// IRs. It rejects unknown versions, unmatched IRs, and invalid patch settings.
func DecodePatchBundle(data []byte) (*PatchBundle, error) {
	if len(data) > MaxPatchBundleSize {
		return nil, fmt.Errorf("patch bundle exceeds %d bytes", MaxPatchBundleSize)
	}
	var bundle PatchBundle
	if err := jsonv2.Unmarshal(data, &bundle, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("invalid patch bundle: %w", err)
	}
	if _, _, err := bundle.validate(); err != nil {
		return nil, err
	}
	return &bundle, nil
}

// Encode writes a validated bundle as JSON.
func (bundle *PatchBundle) Encode() ([]byte, error) {
	if _, _, err := bundle.validate(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(bundle)
	if len(data) > MaxPatchBundleSize {
		return nil, fmt.Errorf("patch bundle exceeds %d bytes", MaxPatchBundleSize)
	}
	return data, err
}

func (bundle *PatchBundle) validate() (*bank.Patch, []cabinetIR, error) {
	if bundle == nil || bundle.Version != patchBundleVersion {
		return nil, nil, fmt.Errorf("unsupported patch bundle version")
	}
	patch, err := bank.DecodeValidatedPatch(bundle.Patch)
	if err != nil {
		return nil, nil, err
	}
	refs, err := patchUserIRs(patch)
	if err != nil {
		return nil, nil, err
	}
	required := make(map[int]bool, len(refs))
	for _, ref := range refs {
		required[ref.slot] = true
	}
	if len(required) == 0 || len(required) != len(bundle.UserIRs) {
		return nil, nil, fmt.Errorf("patch bundle must include exactly the active user IRs")
	}
	for _, entry := range bundle.UserIRs {
		if !required[entry.Slot] {
			return nil, nil, fmt.Errorf("unexpected or repeated user IR slot %d", entry.Slot)
		}
		delete(required, entry.Slot)
		if _, err := ir.NewSlotFromCoefficients(entry.Name, entry.Filename, entry.Coefficients); err != nil {
			return nil, nil, fmt.Errorf("user IR slot %d: %w", entry.Slot, err)
		}
	}
	return patch, refs, nil
}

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
	for _, ref := range refs {
		selection, err := cabinet.UserImpulseResponse(placements[ref.slot])
		if err != nil {
			return nil, nil, err
		}
		if err := patch.Cabinet().SetSelection(ref.channel, selection); err != nil {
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
			if slot := userIRSlot(selection); err == nil && slot != 0 {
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
