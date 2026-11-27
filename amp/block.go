package amp

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// BlockSize is the number of bytes in the amplifier block.
const BlockSize = int(parameterCount)

// Block contains the amplifier settings for one patch.
type Block struct{ data [parameterCount]byte }

// Decode reads the first [BlockSize] bytes from hexStrings. Individual
// parameter accessors report unsupported values, so the block can be
// encoded even if some settings are unrecognized.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto writes the amplifier fields into the existing slice. Entries
// beyond BlockSize are preserved.
func (b *Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < len(b.data) {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, len(b.data), len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

// Value returns the setting for p, or an error for an unknown parameter or
// an unsupported stored value.
func (b *Block) Value(p Parameter) (int, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	return p.decode(b.data[p])
}

// Set changes one amplifier control. An unknown parameter or out-of-range
// value returns an error and leaves the block unchanged. Use [Block.SetModel],
// [Block.SetGainSetting], or [Block.SetSoloEnabled] for the corresponding
// typed settings.
func (b *Block) Set(p Parameter, value int) error {
	raw, err := p.encode(value)
	if err != nil {
		return err
	}
	b.data[p] = raw
	return nil
}
