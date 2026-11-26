// Package sendreturn reads and edits the send and return settings in an IR-200 patch.
package sendreturn

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const PatchKey = "PATCH%SR"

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

// Editor writes directly to the send and return block in the patch.
type Editor struct{ block []string }

func OpenPatch(record map[string][]string) (*Editor, error) {
	block := record[PatchKey]
	if len(block) < BlockSize {
		return nil, fmt.Errorf("%s: need %d bytes, got %d", PatchKey, BlockSize, len(block))
	}
	return &Editor{block: block}, nil
}

func (e *Editor) field(p Parameter) ([]string, error) {
	if len(e.block) < BlockSize {
		return nil, fmt.Errorf("%s: incomplete block", PatchKey)
	}
	if _, err := p.maximum(); err != nil {
		return nil, err
	}
	return e.block[int(p) : int(p)+p.width()], nil
}

func (e *Editor) Value(p Parameter) (int, error) {
	field, err := e.field(p)
	if err != nil {
		return 0, err
	}
	var b Block
	for i, hexString := range field {
		raw, err := hexbyte.Parse(hexString)
		if err != nil {
			return 0, fmt.Errorf("%s[%d]: %w", PatchKey, int(p)+i, err)
		}
		b.data[int(p)+i] = raw
	}
	return b.Value(p)
}

// Set writes one parameter directly to the patch.
func (e *Editor) Set(p Parameter, value int) error {
	field, err := e.field(p)
	if err != nil {
		return err
	}
	var b Block
	if err := b.Set(p, value); err != nil {
		return err
	}
	for i := range field {
		field[i] = hexbyte.Format(b.data[int(p)+i])
	}
	return nil
}

func (e *Editor) Enabled() (bool, error) { v, err := e.Value(Switch); return v == 1, err }
func (e *Editor) SetEnabled(enabled bool) error {
	if enabled {
		return e.Set(Switch, 1)
	}
	return e.Set(Switch, 0)
}

func (b *Block) Enabled() (bool, error) { v, err := b.Value(Switch); return v == 1, err }
func (b *Block) SetEnabled(enabled bool) error {
	if enabled {
		return b.Set(Switch, 1)
	}
	return b.Set(Switch, 0)
}
