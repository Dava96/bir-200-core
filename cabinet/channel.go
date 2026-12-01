package cabinet

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// The cabinet channel keys and level limits.
const (
	KeyA             = Key + "_A"
	KeyB             = Key + "_B"
	MinLevel         = 0
	MaxLevel         = 100
	positionsPerPage = 256
)

// Channel identifies cabinet channel A or B.
type Channel uint8

// The two cabinet channels.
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
	// ChannelSize is the number of bytes in a cabinet channel record.
	ChannelSize
)

var channelKeys = [channelCount]string{A: KeyA, B: KeyB}

// ActiveUserIRSlots gives the one-based user IR slot for each cabinet channel,
// indexed by [A] and [B]. Zero marks a channel with no active user IR. When
// the channels are linked, only A's stored selection applies.
func (b *Block) ActiveUserIRSlots() ([2]int, error) {
	var slots [2]int
	linked, err := b.Linked()
	if err != nil {
		return slots, err
	}
	active := slots[:]
	if linked {
		active = slots[:B]
	}
	for channel := range active {
		selection, err := b.Selection(Channel(channel))
		if err != nil {
			return [2]int{}, err
		}
		active[channel] = selection.UserIRSlot()
	}
	return slots, nil
}

// Selection decodes the cabinet position for ch. The position may be reserved.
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

// SetSelection changes the position for the specified channel. Use
// UserImpulseResponse to translate a physical slot number into a position.
func (b *Block) SetSelection(ch Channel, position Selection) error {
	if !position.supported() {
		return fmt.Errorf("unsupported cabinet position %d", position)
	}
	bank, slot := hexbyte.SplitNibbles(byte(position % positionsPerPage))
	pageHigh, pageLow := hexbyte.SplitNibbles(byte(position / positionsPerPage))
	return b.setChannelBytes(ch, pageHighOffset, []byte{pageHigh, pageLow, bank, slot})
}

// MicLevel returns the simulated microphone level for ch.
func (b *Block) MicLevel(ch Channel) (uint8, error) { return b.level(ch, micLevelOffset) }

// DirectMix returns the direct signal level for ch.
func (b *Block) DirectMix(ch Channel) (uint8, error) { return b.level(ch, directMixOffset) }

// SetMicLevel sets the microphone level for ch on the device's 0 to 100 scale.
func (b *Block) SetMicLevel(ch Channel, value int) error {
	return b.setLevel(ch, micLevelOffset, value)
}

// SetDirectMix sets the amount of direct signal for ch on the device's 0 to 100 scale.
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
