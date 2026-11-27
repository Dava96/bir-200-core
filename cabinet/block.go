package cabinet

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	linkOffset = iota
	outputModeOffset
	adjustOffset
	BlockSize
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

func (b *Block) DecodeChannels(record map[string][]string) error {
	var channels [channelCount][ChannelSize]byte
	for ch, key := range channelKeys {
		if err := hexbyte.Read(key, record[key], channels[ch][:]); err != nil {
			return err
		}
	}
	b.channels = channels
	return nil
}

func (b *Block) EncodeChannelsInto(record map[string][]string) error {
	for _, key := range channelKeys {
		if len(record[key]) < ChannelSize {
			return fmt.Errorf("%s: need %d hexadecimal strings, got %d", key, ChannelSize, len(record[key]))
		}
	}
	for ch, key := range channelKeys {
		hexbyte.Write(record[key], b.channels[ch][:])
	}
	return nil
}
