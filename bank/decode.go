package bank

import (
	"maps"
	"slices"
	"strings"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// DecodePatch reads a patch independently of the source record.
func DecodePatch(blocks EncodedBlocks) (*Patch, error) {
	unprocessedBlocks := maps.Clone(blocks)
	patch := &Patch{preservedBlocks: make(EncodedBlocks)}
	if err := patch.decodeAmplifier(unprocessedBlocks); err != nil {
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
	block, err := amp.Decode(unprocessedBlocks[amp.PatchKey])
	p.takeBlock(unprocessedBlocks, amp.PatchKey, amp.BlockSize, err != nil)
	if err != nil {
		p.rawAmp, err = amp.OpenPatch(p.preservedBlocks)
		return err
	}
	p.amplifier = block
	return nil
}

func (p *Patch) decodeEqualizer(unprocessedBlocks EncodedBlocks) error {
	block, err := eq.Decode(unprocessedBlocks)
	p.takeBlock(unprocessedBlocks, eq.PatchKey, 1, err != nil)
	p.takeBlock(unprocessedBlocks, eq.PatchKey+"_A", eq.ChannelSize, err != nil)
	p.takeBlock(unprocessedBlocks, eq.PatchKey+"_B", eq.ChannelSize, err != nil)
	if err != nil {
		p.rawEQ, err = eq.OpenPatch(p.preservedBlocks)
		return err
	}
	p.equalizer = block
	return nil
}

func (p *Patch) decodeEffectsLoop(unprocessedBlocks EncodedBlocks) error {
	block, err := sendreturn.Decode(unprocessedBlocks[sendreturn.PatchKey])
	p.takeBlock(unprocessedBlocks, sendreturn.PatchKey, sendreturn.BlockSize, err != nil)
	if err != nil {
		p.rawEffectsLoop, err = sendreturn.OpenPatch(p.preservedBlocks)
		return err
	}
	p.effectsLoop = block
	return nil
}

// takeBlock removes a known key from the working map. It keeps a private copy
// if the editor needs the original text or the block contains extra hexadecimal strings.
func (p *Patch) takeBlock(unprocessedBlocks EncodedBlocks, key string, size int, raw bool) {
	hexStrings, ok := unprocessedBlocks[key]
	if !ok {
		return
	}
	delete(unprocessedBlocks, key)
	if raw || len(hexStrings) != size || hasLowercaseHex(hexStrings) {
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
