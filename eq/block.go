package eq

import (
	"fmt"

	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const ChannelSize = int(parameterCount)

// Block contains the link byte and the 22 bytes of each equalizer channel.
type Block struct {
	link     byte
	channels [2][parameterCount]byte
}

func Decode(record map[alb.BlockKey][]string) (Block, error) { return decode(record, PatchBlockKey) }
func DecodeSystem(record map[alb.BlockKey][]string) (Block, error) {
	return decode(record, SystemBlockKey)
}
func decode(record map[alb.BlockKey][]string, key alb.BlockKey) (Block, error) {
	var b Block
	if len(record[key]) < 1 {
		return Block{}, fmt.Errorf("%s: missing link byte", key)
	}
	link, err := hexbyte.Parse(record[key][0])
	if err != nil {
		return Block{}, fmt.Errorf("%s[0]: %w", key, err)
	}
	b.link = link
	for ch, suffix := range [...]alb.BlockKey{"_A", "_B"} {
		if err := hexbyte.Read(key+suffix, record[key+suffix], b.channels[ch][:]); err != nil {
			return Block{}, err
		}
	}
	return b, nil
}

func (b *Block) Encode(record map[alb.BlockKey][]string) error { return b.write(record, PatchBlockKey) }
func (b *Block) EncodeSystem(record map[alb.BlockKey][]string) error {
	return b.write(record, SystemBlockKey)
}
func (b *Block) write(record map[alb.BlockKey][]string, key alb.BlockKey) error {
	// Verify all three lengths before the first write.
	link := record[key]
	channels := [...][]string{record[key+"_A"], record[key+"_B"]}
	if len(link) < 1 {
		return fmt.Errorf("%s: missing link byte", key)
	}
	for ch, field := range channels {
		if len(field) < ChannelSize {
			return fmt.Errorf("%s_%c: need %d bytes, got %d", key, 'A'+ch, ChannelSize, len(field))
		}
	}
	hexbyte.Write(link, []byte{b.link})
	for ch, field := range channels {
		hexbyte.Write(field, b.channels[ch][:])
	}

	return nil
}

func (b *Block) Linked() (bool, error) { return decodeLink(b.link) }
func (b *Block) SetLinked(linked bool) error {
	previous, err := b.Linked()
	if err != nil || previous == linked {
		return err
	}
	if linked {
		b.channels[B] = b.channels[A]
		b.link = switchOn
	} else {
		b.link = switchOff
	}
	return nil
}
func (b *Block) Value(ch Channel, p Parameter) (float64, error) {
	if ch > B || p >= parameterCount {
		return 0, fmt.Errorf("invalid EQ channel %d or parameter %d", ch, p)
	}
	return p.decode(b.channels[ch][p])
}
func (b *Block) Set(ch Channel, p Parameter, value float64) error {
	if ch > B || p >= parameterCount {
		return fmt.Errorf("invalid EQ channel %d or parameter %d", ch, p)
	}
	raw, err := p.encode(value)
	if err != nil {
		return err
	}
	linked, err := b.Linked()
	if err != nil {
		return err
	}
	if linked {
		b.channels[A][p] = raw
		b.channels[B][p] = raw
	} else {
		b.channels[ch][p] = raw
	}
	return nil
}
