package hexbyte

import "fmt"

const (
	nibbleBits = 4
	nibbleMask = (1 << nibbleBits) - 1
)

func JoinNibbles(high, low byte) (byte, error) {
	if high > nibbleMask || low > nibbleMask {
		return 0, fmt.Errorf("invalid nibble pair %02X %02X", high, low)
	}
	return high<<nibbleBits | low, nil
}

func SplitNibbles(value byte) (high, low byte) { return value >> nibbleBits, value & nibbleMask }
