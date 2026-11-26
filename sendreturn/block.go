package sendreturn

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// Block stores the eight bytes of PATCH%SR. A copy has its own settings.
type Block struct{ data [blockSize]byte }

// Decode reads the first eight tokens. It accepts unknown parameter values.
// Use OpenPatch for individual edits if a token contains invalid hexadecimal text.
func Decode(tokens []string) (Block, error) {
	var b Block
	if len(tokens) < blockSize {
		return Block{}, fmt.Errorf("%s: need %d tokens, got %d", PatchKey, blockSize, len(tokens))
	}
	for i := range b.data {
		raw, err := hexbyte.Parse(tokens[i])
		if err != nil {
			return Block{}, fmt.Errorf("%s[%d]: %w", PatchKey, i, err)
		}
		b.data[i] = raw
	}
	return b, nil
}

// WriteTo writes the eight bytes to an existing block. It keeps the spelling
// of equivalent tokens and preserves all tokens after the block.
func (b Block) WriteTo(tokens []string) error {
	if len(tokens) < blockSize {
		return fmt.Errorf("%s: need %d tokens, got %d", PatchKey, blockSize, len(tokens))
	}
	for i, v := range b.data {
		if old, err := hexbyte.Parse(tokens[i]); err != nil || old != v {
			tokens[i] = hexbyte.Format(v)
		}
	}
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
