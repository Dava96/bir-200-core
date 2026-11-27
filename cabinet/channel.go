package cabinet

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	KeyA             = Key + "_A"
	KeyB             = Key + "_B"
	MinLevel         = 0
	MaxLevel         = 100
	positionsPerPage = 256
)

type Channel uint8

const (
	A Channel = iota
	B
	channelCount
)

const (
	pageHighOffset = iota
	pageOffset
	bankOffset
	slotOffset
	micLevelOffset
	directMixOffset
	ChannelSize
)

var channelKeys = [channelCount]string{A: KeyA, B: KeyB}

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

func (b *Block) Selection(ch Channel) (Selection, error) {
	if ch >= channelCount {
		return 0, fmt.Errorf("invalid cabinet channel %d", ch)
	}
	data := &b.channels[ch]
	low, err := hexbyte.JoinNibbles(data[bankOffset], data[slotOffset])
	if err != nil {
		return 0, fmt.Errorf("%s: %w", channelKeys[ch], err)
	}
	page, err := hexbyte.JoinNibbles(data[pageHighOffset], data[pageOffset])
	if err != nil {
		return 0, fmt.Errorf("%s: %w", channelKeys[ch], err)
	}
	position := Selection(page)*positionsPerPage + Selection(low)
	if !position.supported() {
		return position, fmt.Errorf("%s: unsupported cabinet position %d", channelKeys[ch], position)
	}
	return position, nil
}

func (b *Block) SetSelection(ch Channel, position Selection) error {
	if !position.supported() {
		return fmt.Errorf("unsupported cabinet position %d", position)
	}
	bank, slot := hexbyte.SplitNibbles(byte(position % positionsPerPage))
	pageHigh, pageLow := hexbyte.SplitNibbles(byte(position / positionsPerPage))
	return b.setChannelBytes(ch, pageHighOffset, []byte{pageHigh, pageLow, bank, slot})
}

func (b *Block) MicLevel(ch Channel) (uint8, error)  { return b.level(ch, micLevelOffset) }
func (b *Block) DirectMix(ch Channel) (uint8, error) { return b.level(ch, directMixOffset) }
func (b *Block) SetMicLevel(ch Channel, value int) error {
	return b.setLevel(ch, micLevelOffset, value)
}
func (b *Block) SetDirectMix(ch Channel, value int) error {
	return b.setLevel(ch, directMixOffset, value)
}

func (b *Block) level(ch Channel, offset int) (uint8, error) {
	if ch >= channelCount {
		return 0, fmt.Errorf("invalid cabinet channel %d", ch)
	}
	value := b.channels[ch][offset]
	if value > MaxLevel {
		return 0, fmt.Errorf("%s[%d]: unsupported level %d", channelKeys[ch], offset, value)
	}
	return value, nil
}

func (b *Block) setLevel(ch Channel, offset, value int) error {
	if value < MinLevel || value > MaxLevel {
		return fmt.Errorf("cabinet level %d outside %d..%d", value, MinLevel, MaxLevel)
	}
	return b.setChannelBytes(ch, offset, []byte{byte(value)})
}

func (b *Block) setChannelBytes(ch Channel, offset int, data []byte) error {
	if ch >= channelCount {
		return fmt.Errorf("invalid cabinet channel %d", ch)
	}
	if _, err := b.Linked(); err != nil {
		return err
	}
	copy(b.channels[ch][offset:], data)
	return nil
}
