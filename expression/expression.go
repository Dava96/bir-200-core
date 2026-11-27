package expression

import (
	"fmt"

	"github.com/Dava96/bir-200-core/amp"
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

const MinValue = 0

type endpointLayout struct{ offset, width, limit int }

var layouts = [...]endpointLayout{
	AmpGain:     {gainOffset, singleByte, amp.MaxGain},
	AmpLevel:    {ampLevelOffset, singleByte, amp.MaxLevel},
	SoloLevel:   {soloOffset, singleByte, amp.MaxLevel},
	SendLevel:   {sendOffset, nibblePair, sendreturn.MaxLevel},
	ReturnLevel: {returnOffset, nibblePair, sendreturn.MaxLevel},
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
