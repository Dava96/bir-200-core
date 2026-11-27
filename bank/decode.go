package bank

import (
	"maps"
	"slices"
	"strings"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// DecodePatch opens a patch from its encoded blocks. The patch can be edited
// independently of blocks. It keeps unknown blocks and extra bytes at the
// end of known blocks for [Patch.Encode].
func DecodePatch(blocks EncodedBlocks) (*Patch, error) {
	unprocessedBlocks := maps.Clone(blocks)
	patch := &Patch{preservedBlocks: make(EncodedBlocks)}
	if err := patch.decodeMemory(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeAmplifier(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeExpressionPedal(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeAmbience(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeNoiseSuppressor(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeCabinet(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeEqualizer(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeEffectsLoop(unprocessedBlocks); err != nil {
		return nil, err
	}

	for blockKey, hexStrings := range unprocessedBlocks {
		patch.preservedBlocks[blockKey] = slices.Clone(hexStrings)
	}
	return patch, nil
}

func (p *Patch) decodeAmplifier(unprocessedBlocks EncodedBlocks) error {
	block, err := amp.Decode(unprocessedBlocks[amp.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, amp.Key, amp.BlockSize)
	p.amplifier = block
	return nil
}

func (p *Patch) decodeExpressionPedal(unprocessedBlocks EncodedBlocks) error {
	block, err := expression.Decode(unprocessedBlocks[expression.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, expression.Key, expression.BlockSize)
	p.expressionPedal = block
	return nil
}

func (p *Patch) decodeAmbience(unprocessedBlocks EncodedBlocks) error {
	block, err := ambience.Decode(unprocessedBlocks[ambience.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, ambience.Key, ambience.BlockSize)
	p.ambience = block
	return nil
}

func (p *Patch) decodeNoiseSuppressor(unprocessedBlocks EncodedBlocks) error {
	block, err := noisesuppressor.Decode(unprocessedBlocks[noisesuppressor.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, noisesuppressor.Key, noisesuppressor.BlockSize)
	p.noiseSuppressor = block
	return nil
}

func (p *Patch) decodeCabinet(unprocessedBlocks EncodedBlocks) error {
	block, err := cabinet.Decode(unprocessedBlocks[cabinet.Key])
	if err != nil {
		return err
	}
	if err := block.DecodeChannels(unprocessedBlocks); err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, cabinet.KeyA, cabinet.ChannelSize)
	p.takeBlock(unprocessedBlocks, cabinet.KeyB, cabinet.ChannelSize)
	p.takeBlock(unprocessedBlocks, cabinet.Key, cabinet.BlockSize)
	p.cabinet = block
	return nil
}

func (p *Patch) decodeEqualizer(unprocessedBlocks EncodedBlocks) error {
	block, err := eq.Decode(unprocessedBlocks)
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, eq.PatchKey, 1)
	p.takeBlock(unprocessedBlocks, eq.PatchKey+"_A", eq.ChannelSize)
	p.takeBlock(unprocessedBlocks, eq.PatchKey+"_B", eq.ChannelSize)
	p.equalizer = block
	return nil
}

func (p *Patch) decodeEffectsLoop(unprocessedBlocks EncodedBlocks) error {
	block, err := sendreturn.Decode(unprocessedBlocks[sendreturn.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, sendreturn.Key, sendreturn.BlockSize)
	p.effectsLoop = block
	return nil
}

func (p *Patch) takeBlock(unprocessedBlocks EncodedBlocks, key string, size int) {
	hexStrings, ok := unprocessedBlocks[key]
	if !ok {
		return
	}
	delete(unprocessedBlocks, key)
	if len(hexStrings) != size || hasLowercaseHex(hexStrings) {
		p.preservedBlocks[key] = slices.Clone(hexStrings)
	}
}

func hasLowercaseHex(hexStrings []string) bool {
	for _, hexString := range hexStrings {
		if strings.ContainsAny(hexString, "abcdef") {
			return true
		}
	}
	return false
}
