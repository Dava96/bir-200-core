package bank

import (
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

func reserve(record EncodedBlocks, key alb.BlockKey, size int) {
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
	reserve(out, amp.PatchBlockKey, amp.BlockSize)
	if err := p.amplifier.Encode(out[amp.PatchBlockKey]); err != nil {
		return nil, err
	}
	reserve(out, eq.PatchBlockKey, 1)
	for _, key := range []alb.BlockKey{eq.PatchBlockKey + "_A", eq.PatchBlockKey + "_B"} {
		reserve(out, key, eq.ChannelSize)
	}
	if err := p.equalizer.Encode(out); err != nil {
		return nil, err
	}
	reserve(out, sendreturn.PatchBlockKey, sendreturn.BlockSize)
	if err := p.effectsLoop.Encode(out[sendreturn.PatchBlockKey]); err != nil {
		return nil, err
	}
	return out, nil
}
