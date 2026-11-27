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
	// BlockSize is the number of bytes in the ambience block.
	BlockSize
)

// A Block holds the reverb settings for one patch. In a zero Block the
// effect is bypassed and the stored duration is outside the supported range.
// Call [Block.SetTime] before using that block with an active reverb type.
type Block struct{ data [BlockSize]byte }

// Decode reads the stored ambience bytes from a patch. The accessors check
// whether individual settings are in range.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto copies the ambience settings into the first BlockSize entries
// of the supplied slice.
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
