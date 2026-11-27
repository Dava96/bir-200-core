package amp

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const BlockSize = int(parameterCount)

// Block contains the nine bytes of PATCH%AMP.
type Block struct{ data [parameterCount]byte }

// Decode reads the nine known bytes.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto updates the known bytes in a destination block. It preserves extension hexadecimal strings.
func (b *Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < len(b.data) {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, len(b.data), len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

func (b *Block) Value(p Parameter) (int, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	return p.decode(b.data[p])
}

func (b *Block) Set(p Parameter, value int) error {
	raw, err := p.encode(value)
	if err != nil {
		return err
	}
	b.data[p] = raw
	return nil
}
