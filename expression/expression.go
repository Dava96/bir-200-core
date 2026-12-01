// Package expression reads and edits patch and system expression pedal settings.
//
// The preference chooses which settings apply. Within either settings block,
// each function has its own stored endpoints. Choosing a function leaves the
// other ranges available for later use.
package expression

import (
	"fmt"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// Key identifies the expression settings block in an encoded patch.
const Key = "PATCH%CTRL_EXP"

// SystemKey identifies the global expression settings block.
const SystemKey = "SYSTEM%CTRL_EXP"

// Function identifies the control assigned to the expression pedal.
type Function uint8

// Available expression pedal assignments.
const (
	Off Function = iota
	AmpGain
	AmpLevel
	SoloLevel
	SendLevel
	ReturnLevel
)

// Endpoint identifies one of a function's two stored range values.
type Endpoint uint8

// The two endpoints of the pedal's control range.
const (
	Minimum Endpoint = iota
	Maximum
)

// MinValue is the lowest valid range value for any expression function.
const MinValue = 0

type endpointLayout struct{ offset, width, limit int }

var layouts = [...]endpointLayout{
	AmpGain:     {gainOffset, singleByte, amp.MaxGain},
	AmpLevel:    {ampLevelOffset, singleByte, amp.MaxLevel},
	SoloLevel:   {soloOffset, singleByte, amp.MaxLevel},
	SendLevel:   {sendOffset, nibblePair, sendreturn.MaxLevel},
	ReturnLevel: {returnOffset, nibblePair, sendreturn.MaxLevel},
}

// EndpointLimit returns the largest value for either endpoint of f.
// The result is false if f has no endpoints.
func (f Function) EndpointLimit() (int, bool) {
	if f == Off || f > ReturnLevel {
		return 0, false
	}
	return layouts[f].limit, true
}

// Function returns the parameter the pedal currently controls, or Off.
func (b Block) Function() (Function, error) {
	f := Function(b.data[functionOffset])
	if f > ReturnLevel {
		return Off, fmt.Errorf("unknown expression function %d", f)
	}
	return f, nil
}

// SetFunction changes the active assignment and keeps the stored endpoint values.
func (b *Block) SetFunction(f Function) error {
	if f > ReturnLevel {
		return fmt.Errorf("unknown expression function %d", f)
	}
	b.data[functionOffset] = byte(f)
	return nil
}

func layout(f Function, end Endpoint) (endpointLayout, error) {
	if _, ok := f.EndpointLimit(); !ok {
		return endpointLayout{}, fmt.Errorf("expression function %d has no range", f)
	}
	if end > Maximum {
		return endpointLayout{}, fmt.Errorf("invalid expression endpoint %d", end)
	}
	field := layouts[f]
	field.offset += int(end) * field.width
	return field, nil
}
