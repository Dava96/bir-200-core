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
func DecodePatch(record map[string][]string) (*Patch, error) {
	remaining := maps.Clone(record)
	p := &Patch{retained: make(map[string][]string)}
	for _, decode := range [...]func(map[string][]string) error{p.decodeAmplifier, p.decodeEqualizer, p.decodeEffectsLoop} {
		if err := decode(remaining); err != nil {
			return nil, err
		}
	}
	for key, hexStrings := range remaining {
		p.retained[key] = slices.Clone(hexStrings)
	}
	return p, nil
}

func (p *Patch) decodeAmplifier(remaining map[string][]string) error {
	block, err := amp.Decode(remaining[amp.PatchKey])
	p.takeBlock(remaining, amp.PatchKey, amp.BlockSize, err != nil)
	if err != nil {
		p.rawAmp, err = amp.OpenPatch(p.retained)
		return err
	}
	p.amplifier = block
	return nil
}

func (p *Patch) decodeEqualizer(remaining map[string][]string) error {
	block, err := eq.Decode(remaining)
	p.takeBlock(remaining, eq.PatchKey, 1, err != nil)
	p.takeBlock(remaining, eq.PatchKey+"_A", eq.ChannelSize, err != nil)
	p.takeBlock(remaining, eq.PatchKey+"_B", eq.ChannelSize, err != nil)
	if err != nil {
		p.rawEQ, err = eq.OpenPatch(p.retained)
		return err
	}
	p.equalizer = block
	return nil
}

func (p *Patch) decodeEffectsLoop(remaining map[string][]string) error {
	block, err := sendreturn.Decode(remaining[sendreturn.PatchKey])
	p.takeBlock(remaining, sendreturn.PatchKey, sendreturn.BlockSize, err != nil)
	if err != nil {
		p.rawEffectsLoop, err = sendreturn.OpenPatch(p.retained)
		return err
	}
	p.effectsLoop = block
	return nil
}

// takeBlock removes a known key from the working map. It keeps a private copy
// if the editor needs the original text or the block contains extra hexadecimal strings.
func (p *Patch) takeBlock(remaining map[string][]string, key string, size int, raw bool) {
	hexStrings, ok := remaining[key]
	if !ok {
		return
	}
	delete(remaining, key)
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
