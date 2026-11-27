package cabinet

import (
	"fmt"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const Key = "PATCH%CAB"

const (
	linkOffset = iota
	outputModeOffset
	adjustOffset
	BlockSize
)

const (
	MinAdjust      = 0
	MaxAdjust      = 100
	linkOff   byte = 0
	linkOn    byte = 1
)

type OutputMode uint8

const (
	MonoMix OutputMode = iota
	Stereo
)

type Block struct {
	data     [BlockSize]byte
	channels [channelCount][ChannelSize]byte
}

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

func (b Block) Linked() (bool, error) {
	raw := b.data[linkOffset]
	if raw > linkOn {
		return false, fmt.Errorf("%s[%d]: unknown A/B link value 0x%02X", Key, linkOffset, raw)
	}
	return raw == linkOn, nil
}

func (b *Block) SetLinked(linked bool) {
	if linked {
		if b.data[linkOffset] != linkOn {
			copy(b.channels[B][pageOffset:], b.channels[A][pageOffset:])
		}
		b.data[linkOffset] = linkOn
	} else {
		b.data[linkOffset] = linkOff
	}
}

func (b Block) OutputMode() (OutputMode, error) {
	mode := OutputMode(b.data[outputModeOffset])
	if mode > Stereo {
		return 0, fmt.Errorf("%s[%d]: unknown output mode 0x%02X", Key, outputModeOffset, mode)
	}
	return mode, nil
}

func (b *Block) SetOutputMode(mode OutputMode) error {
	if mode > Stereo {
		return fmt.Errorf("%s[%d]: unknown output mode 0x%02X", Key, outputModeOffset, mode)
	}
	b.data[outputModeOffset] = byte(mode)
	return nil
}

func (b Block) Adjust() (uint8, error) {
	raw := b.data[adjustOffset]
	if raw > MaxAdjust {
		return 0, fmt.Errorf("%s[%d]: unsupported adjust byte 0x%02X", Key, adjustOffset, raw)
	}
	return raw, nil
}

func (b *Block) SetAdjust(value int) error {
	if value < MinAdjust || value > MaxAdjust {
		return fmt.Errorf("%s[%d]: adjust %d outside %d..%d", Key, adjustOffset, value, MinAdjust, MaxAdjust)
	}
	b.data[adjustOffset] = byte(value)
	return nil
}
