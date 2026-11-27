package eq

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// ChannelSize is the encoded width of an individual EQ channel.
const ChannelSize = int(parameterCount)

// Block holds an A/B link flag and both channels' equalizer settings.
type Block struct {
	link     byte
	channels [2][parameterCount]byte
}

// Decode reads the link flag and both patch EQ channel blocks from record.
func Decode(record map[string][]string) (Block, error) { return decode(record, PatchKey) }

// DecodeSystem reads the global equalizer from the system blocks in record.
func DecodeSystem(record map[string][]string) (Block, error) {
	return decode(record, SystemKey)
}
func decode(record map[string][]string, key string) (Block, error) {
	var b Block
	if len(record[key]) < 1 {
		return Block{}, fmt.Errorf("%s: missing link byte", key)
	}
	link, err := hexbyte.Parse(record[key][0])
	if err != nil {
		return Block{}, fmt.Errorf("%s[0]: %w", key, err)
	}
	b.link = link
	for ch, suffix := range [...]string{"_A", "_B"} {
		if err := hexbyte.Read(key+suffix, record[key+suffix], b.channels[ch][:]); err != nil {
			return Block{}, err
		}
	}
	return b, nil
}

// EncodeInto updates the existing patch link and channel blocks. All three
// blocks must have room before any bytes are written.
func (b *Block) EncodeInto(record map[string][]string) error { return b.write(record, PatchKey) }

// EncodeSystemInto updates the existing system link and channel blocks. All
// three blocks must have room before any bytes are written.
func (b *Block) EncodeSystemInto(record map[string][]string) error {
	return b.write(record, SystemKey)
}
func (b *Block) write(record map[string][]string, key string) error {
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

// Value returns a decoded setting for ch. Gains and levels are in dB, frequency
// is in Hz, and Q is dimensionless.
func (b *Block) Value(ch Channel, p Parameter) (float64, error) {
	if ch > B || p >= parameterCount {
		return 0, fmt.Errorf("invalid EQ channel %d or parameter %d", ch, p)
	}
	return p.decode(b.channels[ch][p])
}

// Set changes a parameter on one channel. Gains and levels use whole dB
// from -20 to +20. Frequency and Q must match supported device choices.
func (b *Block) Set(ch Channel, p Parameter, value float64) error {
	if ch > B || p >= parameterCount {
		return fmt.Errorf("invalid EQ channel %d or parameter %d", ch, p)
	}
	raw, err := p.encode(value)
	if err != nil {
		return err
	}
	if _, err := b.Linked(); err != nil {
		return err
	}
	b.channels[ch][p] = raw
	return nil
}
