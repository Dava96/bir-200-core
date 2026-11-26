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
func DecodePatch(record PatchRecord) (*Patch, error) {
	unclaimedBlocks := maps.Clone(record)
	patch := &Patch{retained: make(PatchRecord)}
	if err := patch.decodeAmplifier(unclaimedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeEqualizer(unclaimedBlocks); err != nil {
		return nil, err
	}
	if err := patch.decodeEffectsLoop(unclaimedBlocks); err != nil {
		return nil, err
	}

	for blockKey, hexStrings := range unclaimedBlocks {
		patch.retained[blockKey] = slices.Clone(hexStrings)
	}
	return patch, nil
}

func (p *Patch) decodeAmplifier(unclaimedBlocks PatchRecord) error {
	block, err := amp.Decode(unclaimedBlocks[amp.PatchKey])
	p.takeBlock(unclaimedBlocks, amp.PatchKey, amp.BlockSize, err != nil)
	if err != nil {
		p.rawAmp, err = amp.OpenPatch(p.retained)
		return err
	}
	p.amplifier = block
	return nil
}

func (p *Patch) decodeEqualizer(unclaimedBlocks PatchRecord) error {
	block, err := eq.Decode(unclaimedBlocks)
	p.takeBlock(unclaimedBlocks, eq.PatchKey, 1, err != nil)
	p.takeBlock(unclaimedBlocks, eq.PatchKey+"_A", eq.ChannelSize, err != nil)
	p.takeBlock(unclaimedBlocks, eq.PatchKey+"_B", eq.ChannelSize, err != nil)
	if err != nil {
		p.rawEQ, err = eq.OpenPatch(p.retained)
		return err
	}
	p.equalizer = block
	return nil
}

func (p *Patch) decodeEffectsLoop(unclaimedBlocks PatchRecord) error {
	block, err := sendreturn.Decode(unclaimedBlocks[sendreturn.PatchKey])
	p.takeBlock(unclaimedBlocks, sendreturn.PatchKey, sendreturn.BlockSize, err != nil)
	if err != nil {
		p.rawEffectsLoop, err = sendreturn.OpenPatch(p.retained)
		return err
	}
	p.effectsLoop = block
	return nil
}

// takeBlock removes a known key from the working map. It keeps a private copy
// if the editor needs the original text or the block contains extra hexadecimal strings.
func (p *Patch) takeBlock(unclaimedBlocks PatchRecord, key string, size int, raw bool) {
	hexStrings, ok := unclaimedBlocks[key]
	if !ok {
		return
	}
	delete(unclaimedBlocks, key)
	if raw || len(hexStrings) != size || hasLowercaseHex(hexStrings) {
		p.retained[key] = slices.Clone(hexStrings)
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
