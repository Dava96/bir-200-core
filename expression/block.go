package expression

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	functionOffset = 0
	singleByte     = 1
	nibblePair     = 2
	endpointCount  = 2
	gainOffset     = functionOffset + singleByte
	ampLevelOffset = gainOffset + endpointCount*singleByte
	soloOffset     = ampLevelOffset + endpointCount*singleByte
	sendOffset     = soloOffset + endpointCount*singleByte
	returnOffset   = sendOffset + endpointCount*nibblePair
	// BlockSize is the encoded width of the expression pedal settings.
	BlockSize = returnOffset + endpointCount*nibblePair
)

// Block holds the selected function and the stored endpoints for each function.
type Block struct{ data [BlockSize]byte }

// Decode reads the expression pedal configuration from patch bytes.
func Decode(hexStrings []string) (Block, error) { return decode(Key, hexStrings) }

// DecodeSystem reads the expression pedal configuration from system bytes.
func DecodeSystem(hexStrings []string) (Block, error) { return decode(SystemKey, hexStrings) }
func decode(key string, hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto writes the block into the beginning of an existing patch slice.
func (b Block) EncodeInto(hexStrings []string) error { return b.encode(Key, hexStrings) }

// EncodeSystemInto writes the block into the beginning of an existing system slice.
func (b Block) EncodeSystemInto(hexStrings []string) error { return b.encode(SystemKey, hexStrings) }
func (b Block) encode(key string, hexStrings []string) error {
	if len(hexStrings) < BlockSize {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", key, BlockSize, len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

// Value returns an endpoint for f, which can be different from the currently
// assigned function. Off has no endpoints.
func (b Block) Value(f Function, end Endpoint) (uint8, error) {
	field, err := layout(f, end)
	if err != nil {
		return 0, err
	}
	value := b.data[field.offset]
	if field.width == nibblePair {
		value, err = hexbyte.JoinNibbles(value, b.data[field.offset+1])
		if err != nil {
			return 0, fmt.Errorf("expression offset %d: %w", field.offset, err)
		}
	}
	if int(value) > field.limit {
		return 0, fmt.Errorf("expression offset %d: value %d exceeds %d", field.offset, value, field.limit)
	}
	return value, nil
}

// Set updates one endpoint. The upper limit is 120 for amp gain, 100 for amp
// or solo level, and 200 for send or return level. The endpoints are stored
// independently, so changing one leaves the other in place.
func (b *Block) Set(f Function, end Endpoint, value int) error {
	field, err := layout(f, end)
	if err != nil {
		return err
	}
	if value < MinValue || value > field.limit {
		return fmt.Errorf("expression offset %d: value %d outside %d..%d", field.offset, value, MinValue, field.limit)
	}
	if field.width == nibblePair {
		b.data[field.offset], b.data[field.offset+1] = hexbyte.SplitNibbles(byte(value))
	} else {
		b.data[field.offset] = byte(value)
	}
	return nil
}
