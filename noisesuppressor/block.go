package noisesuppressor

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const Key = "PATCH%NS"

type Parameter uint8

const (
	Threshold Parameter = iota
	Release
	parameterCount
)

const (
	MinValue     = 0
	MaxValue     = 100
	ThresholdOff = MinValue
)

const BlockSize = int(parameterCount)

type Block struct{ data [parameterCount]byte }

func Decode(hexStrings []string) (Block, error) {
	var b Block
	if err := hexbyte.Read(Key, hexStrings, b.data[:]); err != nil {
		return Block{}, err
	}
	return b, nil
}

func (b *Block) EncodeInto(hexStrings []string) error {
	if len(hexStrings) < len(b.data) {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", Key, len(b.data), len(hexStrings))
	}
	hexbyte.Write(hexStrings, b.data[:])
	return nil
}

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
