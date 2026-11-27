package sendreturn

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// BlockSize is the device's encoded width for the effects loop.
const BlockSize = 8

// Block contains the effects loop switch, routing, and levels for one patch.
type Block struct{ data [BlockSize]byte }

// Decode reads the effects loop's stored hexadecimal bytes.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto writes the effects loop bytes to an existing slice, leaving any
// entries beyond BlockSize untouched.
func (b Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < BlockSize {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, BlockSize, len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

// Value returns an effects loop setting. Send and return levels range from
// 0 to 200, and adjustment ranges from 0 to 100.
func (b Block) Value(p Parameter) (int, error) {
	maxValue, err := p.maximum()
	if err != nil {
		return 0, err
	}
	raw := b.data[p]
	if p.usesNibblePair() {
		raw, err = hexbyte.JoinNibbles(raw, b.data[p+1])
		if err != nil {
			return 0, fmt.Errorf("%s[%d]: %w", Key, p, err)
		}
	}
	if int(raw) > maxValue {
		return 0, fmt.Errorf("%s[%d]: value %d exceeds %d", Key, p, raw, maxValue)
	}
	return int(raw), nil
}

// Set validates and writes a loop setting. It packs the send and return levels
// into the device's two-byte representation.
func (b *Block) Set(p Parameter, value int) error {
	maxValue, err := p.maximum()
	if err != nil {
		return err
	}
	if value < 0 || value > maxValue {
		return fmt.Errorf("%s[%d]: value %d outside 0..%d", Key, p, value, maxValue)
	}
	if p.usesNibblePair() {
		b.data[p], b.data[p+1] = hexbyte.SplitNibbles(byte(value))
	} else {
		b.data[p] = byte(value)
	}
	return nil
}
