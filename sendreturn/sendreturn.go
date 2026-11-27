// Package sendreturn reads and edits the send and return settings in an IR-200 preset.
package sendreturn

import "github.com/Dava96/bir-200-core/alb"

// Key identifies the send and return block in a userPatch record.
const Key alb.BlockKey = "PATCH%SR"

// Parameter is the offset of the first byte of a setting in PATCH%SR.
type Parameter uint8

const (
	Switch       Parameter = 0
	LoopMode     Parameter = 1
	SendLevel    Parameter = 2
	ReturnLevel  Parameter = 4
	Adjust       Parameter = 6
	LoopPosition Parameter = 7
	BlockSize              = 8
	MaxLevel               = 200
	MaxAdjust              = 100
)

func (b *Block) Enabled() (bool, error) { v, err := b.Value(Switch); return v == 1, err }
func (b *Block) SetEnabled(enabled bool) error {
	if enabled {
		return b.Set(Switch, 1)
	}
	return b.Set(Switch, 0)
}
