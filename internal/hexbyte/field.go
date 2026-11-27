package hexbyte

import "fmt"

const (
	ByteWidth = 1
	PairWidth = 2
)

func ReadValue(src []string, offset, width int) (int, error) {
	if offset < 0 || (width != ByteWidth && width != PairWidth) || offset > len(src)-width {
		return 0, fmt.Errorf("invalid field at %d with width %d", offset, width)
	}
	high, err := Parse(src[offset])
	if err != nil {
		return 0, err
	}
	if width == ByteWidth {
		return int(high), nil
	}
	low, err := Parse(src[offset+1])
	if err != nil {
		return 0, err
	}
	n, err := JoinNibbles(high, low)
	return int(n), err
}

func WriteValue(dst []string, offset, width int, value byte) error {
	if offset < 0 || (width != ByteWidth && width != PairWidth) || offset > len(dst)-width {
		return fmt.Errorf("invalid field at %d with width %d", offset, width)
	}
	if width == ByteWidth {
		Write(dst[offset:], []byte{value})
		return nil
	}
	high, low := SplitNibbles(value)
	Write(dst[offset:], []byte{high, low})
	return nil
}
