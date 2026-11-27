package bank

import (
	"maps"
	"slices"
	"strings"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// DecodePatch reads a patch independently of the source record.
// It returns an error if a known field contains malformed hexadecimal text.
func DecodePatch(blocks EncodedBlocks) (*Patch, error) {
	unprocessedBlocks := maps.Clone(blocks)
	patch := &Patch{preservedBlocks: make(EncodedBlocks)}
	if err := patch.decodeAmplifier(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeNoiseSuppressor(unprocessedBlocks); err != nil {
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

func (p *Patch) decodeNoiseSuppressor(unprocessedBlocks EncodedBlocks) error {
	block, err := noisesuppressor.Decode(unprocessedBlocks[noisesuppressor.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, noisesuppressor.Key, noisesuppressor.BlockSize)
	p.noiseSuppressor = block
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

// takeBlock removes a known key from the working map. It keeps a private copy
// if the block contains lowercase digits or extra fields.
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
