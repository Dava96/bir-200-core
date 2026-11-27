// Package amp exposes the amplifier controls stored in an IR-200 patch.
// The [Gain] parameter controls gain on a scale from 0 to 120. The low,
// middle, or high [GainSetting] is a separate control.
package amp

import "fmt"

// Key identifies the amplifier block in an encoded patch.
const Key = "PATCH%AMP"

// Parameter identifies an amplifier setting, indexed by its position in the block.
type Parameter uint8

// The amplifier parameters accessible through Block.Value and Block.Set.
const (
	ModelType Parameter = iota
	Gain
	Level
	Bass
	Middle
	Treble
	GainSwitch
	SoloSwitch
	SoloLevel
	parameterCount
)

// Upper bounds for gain and for the level and tone controls.
const (
	MaxGain  = 120
	MaxLevel = 100
)

func (p Parameter) maximum() int {
	switch p {
	case ModelType:
		return int(ConcertBass)
	case Gain:
		return MaxGain
	case Level, Bass, Middle, Treble, SoloLevel:
		return MaxLevel
	case GainSwitch:
		return int(GainHigh)
	case SoloSwitch:
		return 1
	default:
		return -1
	}
}

func (p Parameter) decode(raw byte) (int, error) {
	if int(raw) > p.maximum() {
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", Key, p, raw)
	}
	return int(raw), nil
}

func (p Parameter) encode(value int) (byte, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	max := p.maximum()
	if value < 0 || value > max {
		return 0, fmt.Errorf("%s[%d]: value %d outside 0..%d", Key, p, value, max)
	}
	return byte(value), nil
}

// SoloEnabled reports whether the solo boost is active.
func (b *Block) SoloEnabled() (bool, error) {
	v, err := b.Value(SoloSwitch)
	return v == 1, err
}

// SetSoloEnabled switches the solo boost on or off.
func (b *Block) SetSoloEnabled(enabled bool) error {
	if enabled {
		return b.Set(SoloSwitch, 1)
	}
	return b.Set(SoloSwitch, 0)
}
