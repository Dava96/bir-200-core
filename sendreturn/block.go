package sendreturn

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// Block stores the eight bytes of PATCH%SR. A copy has its own settings.
type Block struct{ data [BlockSize]byte }

// Decode reads the first eight hexadecimal strings. It accepts unknown parameter values.
// Use OpenPatch for individual edits if a hexadecimal string is malformed.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(PatchKey, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// Encode writes the eight bytes to an existing block. It keeps the spelling
// of equivalent hexadecimal strings and preserves all hexadecimal strings after the block.
func (b Block) Encode(hexStrings []string) error {
	if len(hexStrings) < BlockSize {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", PatchKey, BlockSize, len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

func (p Parameter) width() int {
	if p == SendLevel || p == ReturnLevel {
		return 2
	}
	return 1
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
		return 0, fmt.Errorf("%s: invalid parameter offset %d", PatchKey, p)
	}
}

func (b Block) Value(p Parameter) (int, error) {
	maxValue, err := p.maximum()
	if err != nil {
		return 0, err
	}
	raw := b.data[p]
	if p.width() == 2 {
		raw, err = hexbyte.JoinNibbles(raw, b.data[p+1])
		if err != nil {
			return 0, fmt.Errorf("%s[%d]: %w", PatchKey, p, err)
		}
	}
	if int(raw) > maxValue {
		return 0, fmt.Errorf("%s[%d]: value %d exceeds %d", PatchKey, p, raw, maxValue)
	}
	return int(raw), nil
}

func (b *Block) Set(p Parameter, value int) error {
	maxValue, err := p.maximum()
	if err != nil {
		return err
	}
	if value < 0 || value > maxValue {
		return fmt.Errorf("%s[%d]: value %d outside 0..%d", PatchKey, p, value, maxValue)
	}
	if p.width() == 2 {
		b.data[p], b.data[p+1] = hexbyte.SplitNibbles(byte(value))
	} else {
		b.data[p] = byte(value)
	}
	return nil
}

// WriteTo writes the effects loop settings to hexadecimal strings.
//
// Deprecated: Use Encode.
func (b Block) WriteTo(hexStrings []string) error { return b.Encode(hexStrings) }
