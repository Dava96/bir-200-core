// Package noisesuppressor reads and edits the IR-200 noise suppressor.
package noisesuppressor

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// Key identifies the noise suppressor block in a userPatch record.
const Key = "PATCH%NS"

// Parameter is the byte offset of a noise suppressor setting.
type Parameter uint8

const (
	Threshold Parameter = iota
	Release
	parameterCount
)

const (
	MinValue = 0
	MaxValue = 100
	// ThresholdOff is the threshold value for OFF.
	ThresholdOff = MinValue
)

// BlockSize is the number of known bytes in PATCH%NS.
const BlockSize = int(parameterCount)

// Block contains the two bytes of PATCH%NS.
type Block struct{ data [parameterCount]byte }

// Decode reads the two known bytes.
func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

// EncodeInto updates the known bytes in a destination block. It preserves extension hexadecimal strings.
func (b *Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < len(b.data) {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, len(b.data), len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

// Value returns the setting in the range 0 to 100.
func (b *Block) Value(p Parameter) (int, error) {
	if p >= parameterCount {
		return 0, fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	raw := b.data[p]
	if raw > MaxValue {
		return 0, fmt.Errorf("%s[%d]: unsupported byte 0x%02X", Key, p, raw)
	}
	return int(raw), nil
}

// Set changes the setting to a value from 0 to 100.
func (b *Block) Set(p Parameter, value int) error {
	if p >= parameterCount {
		return fmt.Errorf("%s: invalid offset %d", Key, p)
	}
	if value < MinValue || value > MaxValue {
		return fmt.Errorf("%s[%d]: value %d outside %d..%d", Key, p, value, MinValue, MaxValue)
	}
	b.data[p] = byte(value)
	return nil
}
