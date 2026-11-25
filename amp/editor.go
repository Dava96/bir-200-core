// Package amp reads and edits the nine amplifier parameters in an IR-200 patch.
package amp

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// PatchKey is the amplifier block in a userPatch record.
const PatchKey = "PATCH%AMP"

// Parameter is a byte offset within the amplifier block.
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
	MaxLevel = 100 // Also applies to the three tone controls and solo level.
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

// Editor holds a view of the patch's original block and edits it in place.
type Editor struct{ block []string }

// OpenPatch accepts extended blocks and defers value validation to individual
// reads and writes so an unfamiliar field does not prevent unrelated edits.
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
	if int(raw) > p.maximum() {
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", PatchKey, p, raw)
	}
	return int(raw), nil
}

// Set validates and rewrites only the selected parameter.
func (e *Editor) Set(p Parameter, value int) error {
	if err := e.validateOffset(p); err != nil {
		return err
	}
	max := p.maximum()
	if value < 0 || value > max {
		return fmt.Errorf("%s[%d]: value %d outside 0..%d", PatchKey, p, value, max)
	}
	e.block[p] = hexbyte.Format(byte(value))
	return nil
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
