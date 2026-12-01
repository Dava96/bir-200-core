package backup

import (
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"fmt"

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
