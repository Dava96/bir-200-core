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
	blockSize              = 8
	MaxLevel               = 200
	MaxAdjust              = 100
)

// Editor writes directly to the send and return block in the patch.
type Editor struct{ block []string }

func OpenPatch(record map[string][]string) (*Editor, error) {
	block := record[PatchKey]
	if len(block) < blockSize {
		return nil, fmt.Errorf("%s: need %d bytes, got %d", PatchKey, blockSize, len(block))
	}
	return &Editor{block: block}, nil
}

func (e *Editor) maximum(p Parameter) (int, error) {
	if len(e.block) < blockSize {
		return 0, fmt.Errorf("%s: incomplete block", PatchKey)
	}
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
		return 0, fmt.Errorf("%s: invalid parameter offset %d", PatchKey, p)
	}
}

func (e *Editor) Value(p Parameter) (int, error) {
	maxVal, err := e.maximum(p)
	if err != nil {
		return 0, err
	}
	var raw byte
	if p == SendLevel || p == ReturnLevel {
		raw, err = hexbyte.ParseNibbles(e.block[p], e.block[p+1])
	} else {
		raw, err = hexbyte.Parse(e.block[p])
	}
	if err != nil {
		return 0, fmt.Errorf("%s[%d]: %w", PatchKey, p, err)
	}
	if int(raw) > maxVal {
		return 0, fmt.Errorf("%s[%d]: value %d exceeds %d", PatchKey, p, raw, maxVal)
	}
	return int(raw), nil
}

// Set writes one parameter. Each level uses two bytes with the high nibble first.
func (e *Editor) Set(p Parameter, value int) error {
	maxVal, err := e.maximum(p)
	if err != nil {
		return err
	}
	if value < 0 || value > maxVal {
		return fmt.Errorf("%s[%d]: value %d outside 0..%d", PatchKey, p, value, maxVal)
	}
	if p == SendLevel || p == ReturnLevel {
		e.block[p], e.block[p+1] = hexbyte.FormatNibbles(byte(value))
	} else {
		e.block[p] = hexbyte.Format(byte(value))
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
