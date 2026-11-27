// Package sendreturn edits the IR-200's per-patch effects loop settings.
// The loop switch, its position, and its signal mode are separate settings.
// Send and return levels use a 0 to 200 scale. Adjust uses a 0 to 100 scale.
package sendreturn

import "fmt"

// Key identifies the send/return block in an encoded patch.
const Key = "PATCH%SR"

// Parameter identifies a setting in the effects loop block.
type Parameter uint8

// Loop parameters and the upper limits of the level and adjustment controls.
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

// Enabled reports whether the loop switch is on.
func (b *Block) Enabled() (bool, error) { v, err := b.Value(Switch); return v == 1, err }

// SetEnabled enables or disables the loop.
func (b *Block) SetEnabled(enabled bool) error {
	if enabled {
		return b.Set(Switch, 1)
	}
	return b.Set(Switch, 0)
}
