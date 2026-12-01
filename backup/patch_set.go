package backup

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/bank"
)

const patchSetVersion = 1

// MaxPatchSetSize is the maximum encoded size of a patch set in bytes.
const MaxPatchSetSize = assignment.MemoryCount * MaxPatchBundleSize

// PatchSet contains patches in the order chosen for sharing. It carries at
// most [assignment.MemoryCount] entries. Decode untrusted JSON with
// [DecodePatchSet].
type PatchSet struct {
	Patches []PatchSetEntry
}

// PatchSetEntry contains a patch and its optional user IRs. If UserIRs is empty,
// the patch keeps its existing cabinet slot references when imported. If IRs
// are included, they must cover every active user IR slot in the patch.
type PatchSetEntry struct {
	Patch   bank.EncodedBlocks `json:"patch"`
	UserIRs []BundledIR        `json:"userIRs,omitempty"`
}

// PatchBundle returns the portable single-patch bundle for entry, or nil if
// entry contains only settings. The returned bundle shares data with entry.
func (entry PatchSetEntry) PatchBundle() *PatchBundle {
	if len(entry.UserIRs) == 0 {
		return nil
	}
	return &PatchBundle{Version: patchBundleVersion, Patch: entry.Patch, UserIRs: entry.UserIRs}
}

type encodedPatchSet struct {
	Version int             `json:"version"`
	Patches []PatchSetEntry `json:"patches"`
}

// DecodePatchSet reads and validates a versioned JSON patch set. It rejects
// unknown members, unsupported versions, and invalid entries.
func DecodePatchSet(data []byte) (*PatchSet, error) {
	if len(data) > MaxPatchSetSize {
		return nil, fmt.Errorf("patch set exceeds %d bytes", MaxPatchSetSize)
	}
	var encoded encodedPatchSet
	if err := jsonv2.Unmarshal(data, &encoded, jsonv2.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("invalid patch set: %w", err)
	}
	if encoded.Version != patchSetVersion {
		return nil, fmt.Errorf("unsupported patch set version %d", encoded.Version)
	}
	set := &PatchSet{Patches: encoded.Patches}
	if err := set.validate(); err != nil {
		return nil, err
	}
	return set, nil
}

// Encode returns the validated patch set as JSON, preserving entry order.
func (set *PatchSet) Encode() ([]byte, error) {
	if err := set.validate(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(encodedPatchSet{Version: patchSetVersion, Patches: set.Patches})
	if len(data) > MaxPatchSetSize {
		return nil, fmt.Errorf("patch set exceeds %d bytes", MaxPatchSetSize)
	}
	return data, err
}

func (set *PatchSet) validate() error {
	if err := set.validateCount(); err != nil {
		return err
	}
	for index, entry := range set.Patches {
		if err := entry.validate(); err != nil {
			return fmt.Errorf("patch %d: %w", index+1, err)
		}
	}
	return nil
}

func (set *PatchSet) validateCount() error {
	if set == nil || len(set.Patches) == 0 || len(set.Patches) > assignment.MemoryCount {
		return fmt.Errorf("patch set must contain between 1 and %d patches", assignment.MemoryCount)
	}
	return nil
}

func (entry PatchSetEntry) validate() error {
	if bundle := entry.PatchBundle(); bundle != nil {
		_, _, err := bundle.validate()
		return err
	}
	_, err := bank.DecodeValidatedPatch(entry.Patch)
	return err
}

// PreparePatchSet remaps bundled IRs in entry order, reusing identical IRs
// across entries. It returns the prepared set and the one-based IR slots that
// would be populated. It leaves f and set unchanged, and returns no plan if
// any entry fails. Settings-only entries keep their original slot references,
// and the plan does not assign new IRs to those slots.
func (f *File) PreparePatchSet(set *PatchSet) (*PatchSet, []int, error) {
	if err := set.validate(); err != nil {
		return nil, nil, err
	}
	planned := *f
	planned.UserPatch = slices.Clone(f.UserPatch)
	for _, entry := range set.Patches {
		if len(entry.UserIRs) == 0 {
			planned.UserPatch = append(planned.UserPatch, entry.Patch)
		}
	}
	remapped := &PatchSet{Patches: make([]PatchSetEntry, 0, len(set.Patches))}
	var added []int
	for index, entry := range set.Patches {
		if bundle := entry.PatchBundle(); bundle != nil {
			prepared, slots, err := planned.PreparePatchBundle(bundle)
			if err == nil {
				err = planned.ApplyPatchBundleIRs(prepared)
			}
			if err != nil {
				return nil, nil, fmt.Errorf("patch %d: %w", index+1, err)
			}
			entry = PatchSetEntry{Patch: prepared.Patch, UserIRs: prepared.UserIRs}
			added = append(added, slots...)
		}
		remapped.Patches = append(remapped.Patches, entry)
	}
	return remapped, added, nil
}
