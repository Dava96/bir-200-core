package system

import (
	"fmt"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

type Settings map[string][]string
type Parameter uint8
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
func (s Settings) Value(p Parameter) (int, error) {
	if int(p) >= len(parameters) {
		return 0, fmt.Errorf("unknown system parameter %d", p)
	}
	return s.read(parameters[p])
}
func (s Settings) Set(p Parameter, value int) error {
	if int(p) >= len(parameters) {
		return fmt.Errorf("unknown system parameter %d", p)
	}
	return s.write(parameters[p], value)
}

const inputKey = "SYSTEM%INPUT"

func inputLevelLayout(slot int) (layout, error) {
	if slot < MinInputSetting || slot > MaxInputSetting {
		return layout{}, fmt.Errorf("input level slot %d outside %d..%d", slot, MinInputSetting, MaxInputSetting)
	}
	return layout{key: inputKey, offset: slot, width: hexbyte.ByteWidth, bias: -MinInputGain, minimum: MinInputGain, maximum: MaxInputGain}, nil
}

func (s Settings) InputLevel(slot int) (int8, error) {
	field, err := inputLevelLayout(slot)
	if err != nil {
		return 0, err
	}
	level, err := s.read(field)
	return int8(level), err
}

func (s Settings) SetInputLevel(slot, dB int) error {
	field, err := inputLevelLayout(slot)
	if err != nil {
		return err
	}
	return s.write(field, dB)
}

func (s Settings) Enabled(p Switch) (bool, error) {
	if int(p) >= len(switches) {
		return false, fmt.Errorf("unknown system switch %d", p)
	}
	value, err := s.read(switches[p])
	return value == 1, err
}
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
func (s Settings) Equalizer() (eq.Block, error)  { return eq.DecodeSystem(s) }
func (s Settings) SetEqualizer(b eq.Block) error { return b.EncodeSystemInto(s) }
func (s Settings) Expression() (expression.Block, error) {
	return expression.DecodeSystem(s[expression.SystemKey])
}
func (s Settings) SetExpression(b expression.Block) error {
	return b.EncodeSystemInto(s[expression.SystemKey])
}

type Control uint8

const (
	OnboardDown Control = iota
	OnboardUp
	ExternalCTL1
	ExternalCTL2
)

var controlKeys = [...]string{"SYSTEM%CTRL_FSW_DOWN", "SYSTEM%CTRL_FSW_UP", "SYSTEM%CTRL_CTL1", "SYSTEM%CTRL_CTL2"}

func (s Settings) Assignment(c Control) (assignment.Assignment, error) {
	if int(c) >= len(controlKeys) {
		return assignment.Assignment{}, fmt.Errorf("unknown control %d", c)
	}
	key := controlKeys[c]
	return assignment.Decode(key, s[key])
}
func (s Settings) SetAssignment(c Control, b assignment.Assignment) error {
	if int(c) >= len(controlKeys) {
		return fmt.Errorf("unknown control %d", c)
	}
	return b.EncodeInto(s[controlKeys[c]])
}
