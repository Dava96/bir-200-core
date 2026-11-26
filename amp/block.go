package amp

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const BlockSize = int(parameterCount)

// Block contains the nine bytes of PATCH%AMP.
type Block struct{ data [parameterCount]byte }

// DecodePatch reads the known settings from a userPatch record.
func DecodePatch(record map[string][]string) (Block, error) {
	return Decode(record[PatchKey])
}

// Decode reads the nine known bytes. OpenPatch permits individual edits if a token is malformed.
func Decode(tokens []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(PatchKey, tokens, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// WriteTo updates the known bytes in a destination block. It preserves extension tokens.
func (b *Block) WriteTo(tokens []string) error {
	if len(tokens) < len(b.data) {
		return fmt.Errorf("%s: need %d tokens, got %d", PatchKey, len(b.data), len(tokens))
	}
	hexbyte.Write(tokens, b.data[:])
	return nil
}

func (b *Block) Value(p Parameter) (int, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", PatchKey, p)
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
