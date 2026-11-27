// Package cabinet handles IR-200 cabinet selections, channel settings, and favorites.
//
// Cabinet selections and favorites use zero-based positions in the cabinet
// list. Physical user IR slots use one-based numbers. Use [UserImpulseResponse]
// to turn a user slot number into a [Selection].
package cabinet

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	linkOffset = iota
	outputModeOffset
	adjustOffset
	// BlockSize is the number of bytes in the shared cabinet block.
	BlockSize
)

// A Block holds the shared settings and both cabinet channel records. Changing
// the link flag leaves the stored channel values in place.
type Block struct {
	data     [BlockSize]byte
	channels [channelCount][ChannelSize]byte
}

// Decode reads the shared cabinet settings. Call DecodeChannels to fill in the
// channel records.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto overwrites the shared cabinet fields in the destination slice.
// It leaves any trailing entries in place.
func (b Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < BlockSize {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, BlockSize, len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

// DecodeChannels reads both channel records from the patch map. If either block
// cannot be read, the existing channel settings are kept.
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

// EncodeChannelsInto overwrites both existing channel records. It checks both
// buffer sizes before writing.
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
