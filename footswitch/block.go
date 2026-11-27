package footswitch

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

type Switch uint8

const (
	Down Switch = iota
	Up
	CTL1
	CTL2
	SwitchCount
)

const (
	KeyDown = "PATCH%CTRL_FSW_DOWN"
	KeyUp   = "PATCH%CTRL_FSW_UP"
	KeyCTL1 = "PATCH%CTRL_CTL1"
	KeyCTL2 = "PATCH%CTRL_CTL2"
)

var keys = [SwitchCount]string{Down: KeyDown, Up: KeyUp, CTL1: KeyCTL1, CTL2: KeyCTL2}

func (s Switch) Key() (string, error) {
	if s >= SwitchCount {
		return "", fmt.Errorf("invalid footswitch %d", s)
	}
	return keys[s], nil
}

const (
	functionOffset = iota
	memoryHigh
	memoryLow
	soloOffset
	eqOffset
	reservedSendReturnOffset
	BlockSize
)

type Function uint8

const (
	Memory Function = iota
	AmpSolo
	EQ
	SendReturn
)

type MemoryTarget uint8

const (
	Decrement MemoryTarget = iota
	Increment
	FirstMemory
)
const MemoryCount = 128
const LastMemory = FirstMemory + MemoryCount - 1

func MemoryNumber(number int) (MemoryTarget, error) {
	if number < 1 || number > MemoryCount {
		return 0, fmt.Errorf("memory number %d outside 1..%d", number, MemoryCount)
	}
	return FirstMemory + MemoryTarget(number-1), nil
}

type SoloMode uint8

const (
	Toggle SoloMode = iota
	Moment
)

type EQTarget uint8

const (
	ChannelA EQTarget = iota
	ChannelB
	BothChannels
)

type Block struct{ data [BlockSize]byte }

func Decode(s Switch, src []string) (Block, error) {
	key, err := s.Key()
	if err != nil {
		return Block{}, err
	}
	var b Block
	if err := hexbyte.Read(key, src, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

func (b Block) EncodeInto(dst []string) error {
	if len(dst) < BlockSize {
		return fmt.Errorf("footswitch needs %d bytes, got %d", BlockSize, len(dst))
	}
	hexbyte.Write(dst, b.data[:])
	return nil
}

func (b Block) Function() (Function, error) {
	f := Function(b.data[functionOffset])
	if f > SendReturn {
		return 0, fmt.Errorf("unknown footswitch function %d", f)
	}
	return f, nil
}
func (b *Block) SetFunction(f Function) error {
	if f > SendReturn {
		return fmt.Errorf("unknown footswitch function %d", f)
	}
	b.data[functionOffset] = byte(f)
	return nil
}

func (b Block) MemoryTarget() (MemoryTarget, error) {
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
func (b *Block) SetMemoryTarget(target MemoryTarget) error {
	if target > LastMemory {
		return fmt.Errorf("unknown memory target %d", target)
	}
	b.data[memoryHigh], b.data[memoryLow] = hexbyte.SplitNibbles(byte(target))
	return nil
}
func (b Block) SoloMode() (SoloMode, error) {
	mode := SoloMode(b.data[soloOffset])
	if mode > Moment {
		return 0, fmt.Errorf("unknown amp solo mode %d", mode)
	}
	return mode, nil
}
func (b *Block) SetSoloMode(mode SoloMode) error {
	if mode > Moment {
		return fmt.Errorf("unknown amp solo mode %d", mode)
	}
	b.data[soloOffset] = byte(mode)
	return nil
}
func (b Block) EQTarget() (EQTarget, error) {
	target := EQTarget(b.data[eqOffset])
	if target > BothChannels {
		return 0, fmt.Errorf("unknown EQ target %d", target)
	}
	return target, nil
}
func (b *Block) SetEQTarget(target EQTarget) error {
	if target > BothChannels {
		return fmt.Errorf("unknown EQ target %d", target)
	}
	b.data[eqOffset] = byte(target)
	return nil
}
