package bank

import (
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

func reserve(record EncodedBlocks, key string, size int) {
	if _, ok := record[key]; !ok {
		record[key] = make([]string, size)
	}
}

// Record returns an independent record for the userPatch array in an .alb file.
func (p *Patch) Record() (EncodedBlocks, error) {
	if p.preservedBlocks == nil {
		return nil, fmt.Errorf("patch has no source record")
	}
	out := make(EncodedBlocks, len(p.preservedBlocks)+5)
	for k, v := range p.preservedBlocks {
		out[k] = slices.Clone(v)
	}
	if p.rawAmp == nil {
		reserve(out, amp.PatchKey, amp.BlockSize)
		if err := p.amplifier.Encode(out[amp.PatchKey]); err != nil {
			return nil, err
		}
	}
	if p.rawEQ == nil {
		reserve(out, eq.PatchKey, 1)
		for _, key := range []string{eq.PatchKey + "_A", eq.PatchKey + "_B"} {
			reserve(out, key, eq.ChannelSize)
		}
		if err := p.equalizer.Encode(out); err != nil {
			return nil, err
		}
	}
	if p.rawEffectsLoop == nil {
		reserve(out, sendreturn.PatchKey, sendreturn.BlockSize)
		if err := p.effectsLoop.Encode(out[sendreturn.PatchKey]); err != nil {
			return nil, err
		}
	}
	return out, nil
}
