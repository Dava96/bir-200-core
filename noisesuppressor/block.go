package noisesuppressor

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// BlockSize is the number of bytes in the noise suppressor block.
const BlockSize = int(parameterCount)

// Block holds the threshold and release settings for one patch.
type Block struct{ data [parameterCount]byte }

// Decode reads the noise suppressor block from hexadecimal strings.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto writes the noise suppressor bytes to the start of the destination
// slice, preserving any trailing data.
func (b *Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < len(b.data) {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, len(b.data), len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

// Value returns the threshold or release value. An unsupported stored value
// returns an error.
func (b *Block) Value(p Parameter) (int, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	raw := b.data[p]
	if raw > MaxValue {
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", Key, p, raw)
	}
	return int(raw), nil
}

// Set changes the threshold or release. The accepted range is 0 to 100, and
// a threshold of zero turns suppression off.
func (b *Block) Set(p Parameter, value int) error {
	if p >= parameterCount {
		return fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	if value < MinValue || value > MaxValue {
		return fmt.Errorf("%s[%d]: value %d outside %d..%d", Key, p, value, MinValue, MaxValue)
	}
	b.data[p] = byte(value)
	return nil
}
