package hexbyte

import "fmt"

func JoinNibbles(high, low byte) (byte, error) {
	if high > 0x0F || low > 0x0F {
		return 0, fmt.Errorf("invalid nibble pair %02X %02X", high, low)
	}
	return high<<4 | low, nil
}

func SplitNibbles(value byte) (high, low byte) { return value >> 4, value & 0x0F }
