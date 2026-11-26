package hexbyte

import "fmt"

// JoinNibbles combines two four-bit values into one byte.
func JoinNibbles(high, low byte) (byte, error) {
	if high > 0x0F || low > 0x0F {
		return 0, fmt.Errorf("invalid nibble pair %02X %02X", high, low)
	}
	return high<<4 | low, nil
}

// SplitNibbles returns the high nibble first and the low nibble second.
func SplitNibbles(value byte) (high, low byte) { return value >> 4, value & 0x0F }
