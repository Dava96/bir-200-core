// Package amp reads and edits the nine amplifier parameters in an IR-200 patch.
package amp

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// PatchKey identifies the amplifier block in a userPatch record.
const PatchKey = "PATCH%AMP"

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

// Editor writes directly to the amplifier block in the patch.
type Editor struct{ block []string }

// OpenPatch accepts blocks with nine or more bytes.
// The editor examines each parameter value only when you read or write that parameter.
func OpenPatch(record map[string][]string) (*Editor, error) {
	block := record[PatchKey]
	if len(block) < int(parameterCount) {
		return nil, fmt.Errorf("%s: need %d bytes, got %d", PatchKey, parameterCount, len(block))
	}
	return &Editor{block: block}, nil
}

func (e *Editor) validateOffset(p Parameter) error {
	if p >= parameterCount || int(p) >= len(e.block) {
		return fmt.Errorf("%s: invalid parameter offset %d", PatchKey, p)
	}
	return nil
}

func (e *Editor) Value(p Parameter) (int, error) {
	if err := e.validateOffset(p); err != nil {
		return 0, err
	}
	raw, err := hexbyte.Parse(e.block[p])
	if err != nil {
		return 0, fmt.Errorf("%s[%d]: %w", PatchKey, p, err)
	}
	return p.decode(raw)
}

func (p Parameter) decode(raw byte) (int, error) {
	if int(raw) > p.maximum() {
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", PatchKey, p, raw)
	}
	return int(raw), nil
}

// Set writes the new value to one parameter. If the value is outside the permitted range, Set returns an error.
func (e *Editor) Set(p Parameter, value int) error {
	if err := e.validateOffset(p); err != nil {
		return err
	}
	raw, err := p.encode(value)
	if err != nil {
		return err
	}
	e.block[p] = hexbyte.Format(raw)
	return nil
}

func (p Parameter) encode(value int) (byte, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", PatchKey, p)
	}
	max := p.maximum()
	if value < 0 || value > max {
		return 0, fmt.Errorf("%s[%d]: value %d outside 0..%d", PatchKey, p, value, max)
	}
	return byte(value), nil
}

func (e *Editor) SoloEnabled() (bool, error) {
	v, err := e.Value(SoloSwitch)
	return v == 1, err
}
func (e *Editor) SetSoloEnabled(enabled bool) error {
	if enabled {
		return e.Set(SoloSwitch, 1)
	}
	return e.Set(SoloSwitch, 0)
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
