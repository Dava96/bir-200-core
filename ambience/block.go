package ambience

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	modeOffset = iota
	typeOffset
	timeOffset
	toneOffset
	levelOffset
	BlockSize
)

type Block struct{ data [BlockSize]byte }

func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

func (b Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < BlockSize {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, BlockSize, len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

func (b Block) read(offset int, min, max byte) (byte, error) {
	raw := b.data[offset]
	if raw < min || raw > max {
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", Key, offset, raw)
	}
	return raw, nil
}
