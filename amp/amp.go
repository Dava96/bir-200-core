// Package amp reads and edits the nine amplifier parameters in an IR-200 patch.
package amp

import (
	"fmt"

	"github.com/Dava96/bir-200-core/alb"
)

// PatchBlockKey identifies the amplifier block in a userPatch record.
const PatchBlockKey alb.BlockKey = "PATCH%AMP"

// Parameter is the byte offset of a setting in the amplifier block.
type Parameter uint8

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

const (
	MaxGain  = 120
	MaxLevel = 100 // MaxLevel also applies to bass, middle, treble, and solo level.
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
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", PatchBlockKey, p, raw)
	}
	return int(raw), nil
}

func (p Parameter) encode(value int) (byte, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", PatchBlockKey, p)
	}
	max := p.maximum()
	if value < 0 || value > max {
		return 0, fmt.Errorf("%s[%d]: value %d outside 0..%d", PatchBlockKey, p, value, max)
	}
	return byte(value), nil
}

func (b *Block) SoloEnabled() (bool, error) {
	v, err := b.Value(SoloSwitch)
	return v == 1, err
}
func (b *Block) SetSoloEnabled(enabled bool) error {
	if enabled {
		return b.Set(SoloSwitch, 1)
	}
	return b.Set(SoloSwitch, 0)
}
