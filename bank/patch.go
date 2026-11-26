package bank

import (
	"fmt"
	"slices"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// Amplifier provides access to the amplifier settings in a patch.
type Amplifier interface {
	Value(amp.Parameter) (int, error)
	Set(amp.Parameter, int) error
	Model() (amp.Model, error)
	SetModel(amp.Model) error
	GainSetting() (amp.GainSetting, error)
	SetGainSetting(amp.GainSetting) error
	SoloEnabled() (bool, error)
	SetSoloEnabled(bool) error
}

// Equalizer provides access to the memory equalizer in a patch.
type Equalizer interface {
	Value(eq.Channel, eq.Parameter) (float64, error)
	Set(eq.Channel, eq.Parameter, float64) error
	Linked() (bool, error)
	SetLinked(bool) error
	Frequency(eq.Channel, eq.MidBand) (eq.Frequency, error)
	SetFrequency(eq.Channel, eq.MidBand, eq.Frequency) error
	QFactor(eq.Channel, eq.MidBand) (eq.QFactor, error)
	SetQFactor(eq.Channel, eq.MidBand, eq.QFactor) error
}

// EffectsLoop provides access to the send and return settings in a patch.
type EffectsLoop interface {
	Value(sendreturn.Parameter) (int, error)
	Set(sendreturn.Parameter, int) error
	Enabled() (bool, error)
	SetEnabled(bool) error
	SignalMode() (sendreturn.SignalMode, error)
	SetSignalMode(sendreturn.SignalMode) error
	Position() (sendreturn.Position, error)
	SetPosition(sendreturn.Position) error
}

// HexString is the source text for one byte. It can contain malformed text.
type HexString = string

// EncodedBlocks maps block keys to their hexadecimal strings.
type EncodedBlocks map[string][]HexString

// Patch owns one userPatch record. Use DecodePatch to load it.
type Patch struct {
	amplifier       amp.Block
	equalizer       eq.Block
	effectsLoop     sendreturn.Block
	preservedBlocks EncodedBlocks
	rawAmp          *amp.Editor
	rawEQ           *eq.Editor
	rawEffectsLoop  *sendreturn.Editor
}

func (p *Patch) Amp() Amplifier {
	if p.rawAmp != nil {
		return p.rawAmp
	}
	return &p.amplifier
}
func (p *Patch) EQ() Equalizer {
	if p.rawEQ != nil {
		return p.rawEQ
	}
	return &p.equalizer
}
func (p *Patch) SendReturn() EffectsLoop {
	if p.rawEffectsLoop != nil {
		return p.rawEffectsLoop
	}
	return &p.effectsLoop
}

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
