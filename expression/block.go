package expression

import (
	"fmt"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/sendreturn"
)

const Key = "PATCH%CTRL_EXP"
const SystemKey = "SYSTEM%CTRL_EXP"

type Function uint8

const (
	Off Function = iota
	AmpGain
	AmpLevel
	SoloLevel
	SendLevel
	ReturnLevel
)

type Endpoint uint8

const (
	Minimum Endpoint = iota
	Maximum
)

const (
	functionOffset = 0
	singleByte     = 1
	nibblePair     = 2
	endpointCount  = 2
	gainOffset     = functionOffset + singleByte
	ampLevelOffset = gainOffset + endpointCount*singleByte
	soloOffset     = ampLevelOffset + endpointCount*singleByte
	sendOffset     = soloOffset + endpointCount*singleByte
	returnOffset   = sendOffset + endpointCount*nibblePair
	BlockSize      = returnOffset + endpointCount*nibblePair
	MinValue       = 0
)

type endpointLayout struct{ offset, width, limit int }

var layouts = [...]endpointLayout{
	AmpGain:     {gainOffset, singleByte, amp.MaxGain},
	AmpLevel:    {ampLevelOffset, singleByte, amp.MaxLevel},
	SoloLevel:   {soloOffset, singleByte, amp.MaxLevel},
	SendLevel:   {sendOffset, nibblePair, sendreturn.MaxLevel},
	ReturnLevel: {returnOffset, nibblePair, sendreturn.MaxLevel},
}

type Block struct{ data [BlockSize]byte }

func Decode(hexStrings []string) (Block, error)       { return decode(Key, hexStrings) }
func DecodeSystem(hexStrings []string) (Block, error) { return decode(SystemKey, hexStrings) }
func decode(key string, hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

func (b Block) EncodeInto(hexStrings []string) error       { return b.encode(Key, hexStrings) }
func (b Block) EncodeSystemInto(hexStrings []string) error { return b.encode(SystemKey, hexStrings) }
func (b Block) encode(key string, hexStrings []string) error {
	if len(hexStrings) < BlockSize {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", key, BlockSize, len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

func (b Block) Function() (Function, error) {
	f := Function(b.data[functionOffset])
	if f > ReturnLevel {
		return Off, fmt.Errorf("unknown expression function %d", f)
	}
	return f, nil
}

func (b *Block) SetFunction(f Function) error {
	if f > ReturnLevel {
		return fmt.Errorf("unknown expression function %d", f)
	}
	b.data[functionOffset] = byte(f)
	return nil
}

func layout(f Function, end Endpoint) (endpointLayout, error) {
	if f == Off || f > ReturnLevel {
		return endpointLayout{}, fmt.Errorf("expression function %d has no range", f)
	}
	if end > Maximum {
		return endpointLayout{}, fmt.Errorf("invalid expression endpoint %d", end)
	}
	field := layouts[f]
	field.offset += int(end) * field.width
	return field, nil
}

func (b Block) Value(f Function, end Endpoint) (uint8, error) {
	field, err := layout(f, end)
	if err != nil {
		return 0, err
	}
	value := b.data[field.offset]
	if field.width == nibblePair {
		value, err = hexbyte.JoinNibbles(value, b.data[field.offset+1])
		if err != nil {
			return 0, fmt.Errorf("expression offset %d: %w", field.offset, err)
		}
	}
	if int(value) > field.limit {
		return 0, fmt.Errorf("expression offset %d: value %d exceeds %d", field.offset, value, field.limit)
	}
	return value, nil
}

func (b *Block) Set(f Function, end Endpoint, value int) error {
	field, err := layout(f, end)
	if err != nil {
		return err
	}
	if value < MinValue || value > field.limit {
		return fmt.Errorf("expression offset %d: value %d outside %d..%d", field.offset, value, MinValue, field.limit)
	}
	if field.width == nibblePair {
		b.data[field.offset], b.data[field.offset+1] = hexbyte.SplitNibbles(byte(value))
	} else {
		b.data[field.offset] = byte(value)
	}
	return nil
}
