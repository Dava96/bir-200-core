package sendreturn

import "fmt"

const Key = "PATCH%SR"

type Parameter uint8

const (
	Switch       Parameter = 0
	LoopMode     Parameter = 1
	SendLevel    Parameter = 2
	ReturnLevel  Parameter = 4
	Adjust       Parameter = 6
	LoopPosition Parameter = 7
	MaxLevel               = 200
	MaxAdjust              = 100
)

func (p Parameter) usesNibblePair() bool {
	return p == SendLevel || p == ReturnLevel
}

func (p Parameter) maximum() (int, error) {
	switch p {
	case Switch:
		return 1, nil
	case LoopMode:
		return int(DirectMixStereo), nil
	case SendLevel, ReturnLevel:
		return MaxLevel, nil
	case Adjust:
		return MaxAdjust, nil
	case LoopPosition:
		return int(PostEQ), nil
	default:
		return 0, fmt.Errorf("%s: invalid parameter offset %d", Key, p)
	}
}

func (b *Block) Enabled() (bool, error) { v, err := b.Value(Switch); return v == 1, err }
func (b *Block) SetEnabled(enabled bool) error {
	if enabled {
		return b.Set(Switch, 1)
	}
	return b.Set(Switch, 0)
}
