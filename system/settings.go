// Package system reads and edits the global settings blocks in an IR-200 backup.
//
// Scalar setters update the stored hexadecimal fields in place.
// [Settings.Equalizer], [Settings.Expression], and
// [Settings.Assignment] return decoded values. Write changes to those values
// back using the corresponding setter before encoding the backup.
package system

import (
	"fmt"
	"maps"
	"slices"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// Settings maps system block keys to their hexadecimal fields. Use settings
// from a backup with the desired blocks already present.
type Settings map[string][]string

// Clone returns an independent copy of the settings and their stored blocks.
// If the receiver is nil, Clone returns nil.
func (s Settings) Clone() Settings {
	cloned := maps.Clone(s)
	for key, fields := range cloned {
		cloned[key] = slices.Clone(fields)
	}
	return cloned
}

// Parameter identifies an integer setting for Value and Set.
type Parameter uint8

// Switch identifies a two-state setting for Enabled and SetEnabled.
type Switch uint8
type layout struct {
	key                                   string
	offset, width, bias, minimum, maximum int
}

func (s Settings) read(f layout) (int, error) {
	raw, err := hexbyte.ReadValue(s[f.key], f.offset, f.width)
	if err != nil {
		return 0, fmt.Errorf("%s[%d]: %w", f.key, f.offset, err)
	}
	value := raw - f.bias
	if value < f.minimum || value > f.maximum {
		return 0, fmt.Errorf("%s[%d]: unsupported value %d", f.key, f.offset, value)
	}
	return value, nil
}
func (s Settings) write(f layout, value int) error {
	if value < f.minimum || value > f.maximum {
		return fmt.Errorf("%s[%d]: %d outside %d..%d", f.key, f.offset, value, f.minimum, f.maximum)
	}
	return hexbyte.WriteValue(s[f.key], f.offset, f.width, byte(value+f.bias))
}

// Value reads a setting in its decoded units and checks the supported range.
func (s Settings) Value(p Parameter) (int, error) {
	if int(p) >= len(parameters) {
		return 0, fmt.Errorf("unknown system parameter %d", p)
	}
	return s.read(parameters[p])
}

// Set validates and writes a value using the same units as Value. A missing or
// undersized destination block returns an error. A Memory Extent edit must
// form a valid range with the stored endpoint. Use [Settings.SetMemoryRange]
// to change both endpoints together.
func (s Settings) Set(p Parameter, value int) error {
	if int(p) >= len(parameters) {
		return fmt.Errorf("unknown system parameter %d", p)
	}
	switch p {
	case MemoryRangeMin:
		maximum, err := s.Value(MemoryRangeMax)
		if err != nil {
			return err
		}
		return s.SetMemoryRange(value, maximum)
	case MemoryRangeMax:
		minimum, err := s.Value(MemoryRangeMin)
		if err != nil {
			return err
		}
		return s.SetMemoryRange(minimum, value)
	default:
		return s.write(parameters[p], value)
	}
}

// SetMemoryRange sets the inclusive range of selectable memories (1 through
// MaxMemory). A minimum above the maximum returns an error. If either endpoint
// or the destination block is invalid, the original settings remain intact.
func (s Settings) SetMemoryRange(minimum, maximum int) error {
	if minimum > maximum {
		return fmt.Errorf("minimum memory %d exceeds maximum memory %d", minimum, maximum)
	}
	first, last := parameters[MemoryRangeMin], parameters[MemoryRangeMax]
	fields := s[first.key]
	staged := Settings{first.key: slices.Clone(fields)}
	if err := staged.write(first, minimum); err != nil {
		return err
	}
	if err := staged.write(last, maximum); err != nil {
		return err
	}
	copy(fields, staged[first.key])
	return nil
}

const inputKey = "SYSTEM%INPUT"

func inputLevelLayout(slot int) (layout, error) {
	if slot < MinInputSetting || slot > MaxInputSetting {
		return layout{}, fmt.Errorf("input level slot %d outside %d..%d", slot, MinInputSetting, MaxInputSetting)
	}
	return layout{key: inputKey, offset: slot, width: hexbyte.ByteWidth, bias: -MinInputGain, minimum: MinInputGain, maximum: MaxInputGain}, nil
}

// InputLevel returns the input gain in dB for profile 1 through 10.
func (s Settings) InputLevel(slot int) (int8, error) {
	field, err := inputLevelLayout(slot)
	if err != nil {
		return 0, err
	}
	level, err := s.read(field)
	return int8(level), err
}

// SetInputLevel sets the gain in dB for input profile 1 through 10. It accepts
// -20 through +20 dB and leaves the block unchanged if it returns an error.
func (s Settings) SetInputLevel(slot, dB int) error {
	field, err := inputLevelLayout(slot)
	if err != nil {
		return err
	}
	return s.write(field, dB)
}

// Enabled reads a system switch. An invalid stored switch value returns an error.
func (s Settings) Enabled(p Switch) (bool, error) {
	if int(p) >= len(switches) {
		return false, fmt.Errorf("unknown system switch %d", p)
	}
	value, err := s.read(switches[p])
	return value == 1, err
}

// SetEnabled sets the state of a system switch.
func (s Settings) SetEnabled(p Switch, enabled bool) error {
	if int(p) >= len(switches) {
		return fmt.Errorf("unknown system switch %d", p)
	}
	value := 0
	if enabled {
		value = 1
	}
	return s.write(switches[p], value)
}

// Equalizer returns a decoded copy of the global equalizer settings.
func (s Settings) Equalizer() (eq.Block, error) { return eq.DecodeSystem(s) }

// SetEqualizer writes the global equalizer settings back to the system blocks.
// The link block and both channel blocks must already have room for the settings.
// If any block is missing or too short, SetEqualizer writes nothing.
func (s Settings) SetEqualizer(b eq.Block) error { return b.EncodeSystemInto(s) }

// Expression returns a decoded copy of the global expression pedal settings.
func (s Settings) Expression() (expression.Block, error) {
	return expression.DecodeSystem(s[expression.SystemKey])
}

// SetExpression writes the global expression pedal settings to their existing block.
func (s Settings) SetExpression(b expression.Block) error {
	return b.EncodeSystemInto(s[expression.SystemKey])
}

// Control identifies a footswitch or external control whose assignment can be edited.
type Control uint8

// Controls supported by Assignment and SetAssignment.
const (
	OnboardDown Control = iota
	OnboardUp
	ExternalCTL1
	ExternalCTL2
)

var controlKeys = [...]string{"SYSTEM%CTRL_FSW_DOWN", "SYSTEM%CTRL_FSW_UP", "SYSTEM%CTRL_CTL1", "SYSTEM%CTRL_CTL2"}

// Assignment reads a copy of the global assignment for the specified control.
func (s Settings) Assignment(c Control) (assignment.Assignment, error) {
	if int(c) >= len(controlKeys) {
		return assignment.Assignment{}, fmt.Errorf("unknown control %d", c)
	}
	key := controlKeys[c]
	return assignment.Decode(key, s[key])
}

// SetAssignment stores the global assignment for the specified control.
func (s Settings) SetAssignment(c Control, b assignment.Assignment) error {
	if int(c) >= len(controlKeys) {
		return fmt.Errorf("unknown control %d", c)
	}
	return b.EncodeInto(s[controlKeys[c]])
}
