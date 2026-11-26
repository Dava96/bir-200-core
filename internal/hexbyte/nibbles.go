package hexbyte

import "fmt"

// ParseNibbles reads one byte from two hexadecimal tokens. Each token contains four bits.
func ParseNibbles(high, low string) (byte, error) {
	hi, err := parseNibble(high)
	if err != nil {
		return 0, err
	}
	lo, err := parseNibble(low)
	if err != nil {
		return 0, err
	}
	return hi<<4 | lo, nil
}

func parseNibble(token string) (byte, error) {
	value, err := Parse(token)
	if err != nil {
		return 0, err
	}
	if value > 0x0F {
		return 0, fmt.Errorf("invalid nibble %q", token)
	}
	return value, nil
}

// FormatNibbles returns the high nibble first and the low nibble second.
func FormatNibbles(value byte) (high, low string) {
	return Format(value >> 4), Format(value & 0x0F)
}
