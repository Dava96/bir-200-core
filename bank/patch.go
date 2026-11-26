package bank

import (
	"fmt"
	"slices"
	"strings"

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

// Patch owns one userPatch record. Use DecodePatch to load it.
type Patch struct {
	amplifier      amp.Block
	equalizer      eq.Block
	effectsLoop    sendreturn.Block
	retained       map[string][]string
	rawAmp         *amp.Editor
	rawEQ          *eq.Editor
	rawEffectsLoop *sendreturn.Editor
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

// DecodePatch reads a patch independently of the source record. If a domain
// contains malformed text, its editor uses a private copy of those tokens.
func DecodePatch(record map[string][]string) (*Patch, error) {
	p := &Patch{retained: make(map[string][]string)}
	var ampErr, eqErr, effectsLoopErr error
	p.amplifier, ampErr = amp.Decode(record[amp.PatchKey])
	p.equalizer, eqErr = eq.DecodePatch(record)
	p.effectsLoop, effectsLoopErr = sendreturn.Decode(record[sendreturn.PatchKey])
	for key, tokens := range record {
		size, raw := 0, false
		switch key {
		case amp.PatchKey:
			size, raw = amp.BlockSize, ampErr != nil
		case sendreturn.PatchKey:
			size, raw = sendreturn.BlockSize, effectsLoopErr != nil
		case eq.PatchKey:
			size, raw = 1, eqErr != nil
		case eq.PatchKey + "_A", eq.PatchKey + "_B":
			size, raw = eq.ChannelSize, eqErr != nil
		default:
			p.retained[key] = slices.Clone(tokens)
			continue
		}
		if raw || len(tokens) != size || hasLowercaseHex(tokens) {
			p.retained[key] = slices.Clone(tokens)
		}
	}
	var err error
	if ampErr != nil {
		p.rawAmp, err = amp.OpenPatch(p.retained)
		if err != nil {
			return nil, err
		}
	}
	if eqErr != nil {
		p.rawEQ, err = eq.OpenPatch(p.retained)
		if err != nil {
			return nil, err
		}
	}
	if effectsLoopErr != nil {
		p.rawEffectsLoop, err = sendreturn.OpenPatch(p.retained)
		if err != nil {
			return nil, err
		}
	}
	return p, nil
}

func hasLowercaseHex(tokens []string) bool {
	for _, token := range tokens {
		if strings.ContainsAny(token, "abcdef") {
			return true
		}
	}
	return false
}

func reserve(record map[string][]string, key string, size int) {
	if _, ok := record[key]; !ok {
		record[key] = make([]string, size)
	}
}

// Record returns an independent record for the userPatch array in an .alb file.
func (p *Patch) Record() (map[string][]string, error) {
	if p.retained == nil {
		return nil, fmt.Errorf("patch has no source record")
	}
	out := make(map[string][]string, len(p.retained)+5)
	for k, v := range p.retained {
		out[k] = slices.Clone(v)
	}
	if p.rawAmp == nil {
		reserve(out, amp.PatchKey, amp.BlockSize)
		if err := p.amplifier.WriteTo(out[amp.PatchKey]); err != nil {
			return nil, err
		}
	}
	if p.rawEQ == nil {
		reserve(out, eq.PatchKey, 1)
		for _, key := range []string{eq.PatchKey + "_A", eq.PatchKey + "_B"} {
			reserve(out, key, eq.ChannelSize)
		}
		if err := p.equalizer.WritePatch(out); err != nil {
			return nil, err
		}
	}
	if p.rawEffectsLoop == nil {
		reserve(out, sendreturn.PatchKey, sendreturn.BlockSize)
		if err := p.effectsLoop.WriteTo(out[sendreturn.PatchKey]); err != nil {
			return nil, err
		}
	}
	return out, nil
}
