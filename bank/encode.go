package bank

import (
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

const knownPatchBlockCount = 17

func reserve(record EncodedBlocks, key string, size int) {
	if _, ok := record[key]; !ok {
		record[key] = make([]string, size)
	}
}

// Encode creates a fresh record with the current patch settings and its preserved
// data. The patch needs a source record from DecodePatch.
func (p *Patch) Encode() (EncodedBlocks, error) {
	if p.preservedBlocks == nil {
		return nil, fmt.Errorf("patch has no source record")
	}
	out := make(EncodedBlocks, len(p.preservedBlocks)+knownPatchBlockCount)
	for k, v := range p.preservedBlocks {
		out[k] = slices.Clone(v)
	}
	if err := p.encodeMemory(out); err != nil {
		return nil, err
	}
	reserve(out, amp.Key, amp.BlockSize)
	if err := p.amplifier.EncodeInto(out[amp.Key]); err != nil {
		return nil, err
	}
	reserve(out, expression.Key, expression.BlockSize)
	if err := p.expressionPedal.EncodeInto(out[expression.Key]); err != nil {
		return nil, err
	}
	reserve(out, ambience.Key, ambience.BlockSize)
	if err := p.ambience.EncodeInto(out[ambience.Key]); err != nil {
		return nil, err
	}
	reserve(out, noisesuppressor.Key, noisesuppressor.BlockSize)
	if err := p.noiseSuppressor.EncodeInto(out[noisesuppressor.Key]); err != nil {
		return nil, err
	}
	reserve(out, cabinet.Key, cabinet.BlockSize)
	if err := p.cabinet.EncodeInto(out[cabinet.Key]); err != nil {
		return nil, err
	}
	reserve(out, cabinet.KeyA, cabinet.ChannelSize)
	reserve(out, cabinet.KeyB, cabinet.ChannelSize)
	if err := p.cabinet.EncodeChannelsInto(out); err != nil {
		return nil, err
	}
	reserve(out, eq.PatchKey, 1)
	for _, key := range []string{eq.PatchKeyA, eq.PatchKeyB} {
		reserve(out, key, eq.ChannelSize)
	}
	if err := p.equalizer.EncodeInto(out); err != nil {
		return nil, err
	}
	reserve(out, sendreturn.Key, sendreturn.BlockSize)
	if err := p.effectsLoop.EncodeInto(out[sendreturn.Key]); err != nil {
		return nil, err
	}
	return out, nil
}
