package bank

import (
	"maps"
	"slices"
	"strings"

	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// DecodePreset reads a preset independently of the source record.
// It returns an error if a known field contains malformed hexadecimal text.
func DecodePreset(blocks EncodedBlocks) (*Preset, error) {
	unprocessedBlocks := maps.Clone(blocks)
	preset := &Preset{preservedBlocks: make(EncodedBlocks)}
	if err := preset.decodeAmplifier(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := preset.decodeEqualizer(unprocessedBlocks); err != nil {
		return nil, err
	}
	if err := preset.decodeEffectsLoop(unprocessedBlocks); err != nil {
		return nil, err
	}

	for blockKey, hexStrings := range unprocessedBlocks {
		preset.preservedBlocks[blockKey] = slices.Clone(hexStrings)
	}
	return preset, nil
}

func (p *Preset) decodeAmplifier(unprocessedBlocks EncodedBlocks) error {
	block, err := amp.Decode(unprocessedBlocks[amp.Key])
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, amp.Key, amp.BlockSize)
	p.amplifier = block
	return nil
}

func (p *Preset) decodeEqualizer(unprocessedBlocks EncodedBlocks) error {
	block, err := eq.Decode(unprocessedBlocks)
	if err != nil {
		return err
	}
	p.takeBlock(unprocessedBlocks, eq.PresetKey, 1)
	p.takeBlock(unprocessedBlocks, eq.PresetKey+"_A", eq.ChannelSize)
	p.takeBlock(unprocessedBlocks, eq.PresetKey+"_B", eq.ChannelSize)
	p.equalizer = block
	return nil
}

func (p *Preset) decodeEffectsLoop(unprocessedBlocks EncodedBlocks) error {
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
func (p *Preset) takeBlock(unprocessedBlocks EncodedBlocks, key alb.BlockKey, size int) {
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
