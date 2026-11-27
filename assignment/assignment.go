// Package assignment handles functions assigned to the IR-200's footswitches
// and external controls.
//
// A switch has one active function and retains the settings for its other
// functions. To assign a switch to recall a specific memory, select [Memory]
// and use [MemoryNumber] to translate the displayed number into a target.
package assignment

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	functionOffset = iota
	memoryHigh
	memoryLow
	soloOffset
	eqOffset
	reservedSendReturnOffset
	// BlockSize is the number of bytes in a switch assignment.
	BlockSize
)

// Function identifies the action a switch performs.
type Function uint8

// The actions available for a switch assignment.
const (
	Memory Function = iota
	AmpSolo
	EQ
	SendReturn
)

// MemoryTarget specifies a relative memory step or an absolute destination.
type MemoryTarget uint8

// Relative memory steps and the first absolute memory target.
const (
	Decrement MemoryTarget = iota
	Increment
	FirstMemory
)

// MemoryCount is the number of stored memories addressable by a switch.
const MemoryCount = 128

// LastMemory is the target for the final stored memory.
const LastMemory = FirstMemory + MemoryCount - 1

// MemoryNumber converts a displayed memory number from 1 through 128 to an
// absolute switch target.
func MemoryNumber(number int) (MemoryTarget, error) {
	if number < 1 || number > MemoryCount {
		return 0, fmt.Errorf("memory number %d outside 1..%d", number, MemoryCount)
	}
	return FirstMemory + MemoryTarget(number-1), nil
}

// SoloMode specifies how a switch controls amp solo.
type SoloMode uint8

// The latching and momentary solo switch modes.
const (
	Toggle SoloMode = iota
	Moment
)

// EQTarget selects the channels affected by an EQ switch.
type EQTarget uint8

// The per-channel and combined EQ switch targets.
const (
	ChannelA EQTarget = iota
	ChannelB
	BothChannels
)

// An Assignment stores a switch's active action and the settings for each
// action. Use [Assignment.SetFunction] to switch between them.
type Assignment struct{ data [BlockSize]byte }

// Decode reads one assignment block as hexadecimal bytes. The block key is
// used to identify malformed input in errors.
func Decode(key string, src []string) (Assignment, error) {
	var b Assignment
	if err := hexbyte.Read(key, src, b.data[:]); err != nil {
		return Assignment{}, err
	}
	return b, nil
}

// EncodeInto writes the assignment to an existing buffer and keeps any bytes
// after the assignment fields.
func (b Assignment) EncodeInto(dst []string) error {
	if len(dst) < BlockSize {
		return fmt.Errorf("switch assignment needs %d bytes, got %d", BlockSize, len(dst))
	}
	hexbyte.Write(dst, b.data[:])
	return nil
}

// Function returns the action currently assigned to the switch.
func (b Assignment) Function() (Function, error) {
	f := Function(b.data[functionOffset])
	if f > SendReturn {
		return 0, fmt.Errorf("unknown switch function %d", f)
	}
	return f, nil
}

// SetFunction changes the action without clearing the settings for other actions.
func (b *Assignment) SetFunction(f Function) error {
	if f > SendReturn {
		return fmt.Errorf("unknown switch function %d", f)
	}
	b.data[functionOffset] = byte(f)
	return nil
}

// MemoryTarget returns the stored destination for the Memory function.
func (b Assignment) MemoryTarget() (MemoryTarget, error) {
	value, err := hexbyte.JoinNibbles(b.data[memoryHigh], b.data[memoryLow])
	if err != nil {
		return 0, err
	}
	target := MemoryTarget(value)
	if target > LastMemory {
		return 0, fmt.Errorf("unknown memory target %d", target)
	}
	return target, nil
}

// SetMemoryTarget sets a relative step or absolute memory destination. Use
// MemoryNumber to build an absolute target from a displayed memory number.
func (b *Assignment) SetMemoryTarget(target MemoryTarget) error {
	if target > LastMemory {
		return fmt.Errorf("unknown memory target %d", target)
	}
	b.data[memoryHigh], b.data[memoryLow] = hexbyte.SplitNibbles(byte(target))
	return nil
}

// SoloMode returns the stored amp solo switch behavior.
func (b Assignment) SoloMode() (SoloMode, error) {
	mode := SoloMode(b.data[soloOffset])
	if mode > Moment {
		return 0, fmt.Errorf("unknown amp solo mode %d", mode)
	}
	return mode, nil
}

// SetSoloMode assigns toggle or momentary behavior for amp solo.
func (b *Assignment) SetSoloMode(mode SoloMode) error {
	if mode > Moment {
		return fmt.Errorf("unknown amp solo mode %d", mode)
	}
	b.data[soloOffset] = byte(mode)
	return nil
}

// EQTarget reports which channels the stored EQ action applies to.
func (b Assignment) EQTarget() (EQTarget, error) {
	target := EQTarget(b.data[eqOffset])
	if target > BothChannels {
		return 0, fmt.Errorf("unknown EQ target %d", target)
	}
	return target, nil
}

// SetEQTarget chooses channel A, channel B, or both for the EQ action.
func (b *Assignment) SetEQTarget(target EQTarget) error {
	if target > BothChannels {
		return fmt.Errorf("unknown EQ target %d", target)
	}
	b.data[eqOffset] = byte(target)
	return nil
}
