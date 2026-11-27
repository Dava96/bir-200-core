package hexbyte

import (
	"fmt"
	"strconv"
)

const hexDigitsPerByte = 2

func Parse(hexString string) (byte, error) {
	if len(hexString) == hexDigitsPerByte {
		n, err := strconv.ParseUint(hexString, 16, 8)
		if err == nil {
			return byte(n), nil
		}
	}
	return 0, fmt.Errorf("invalid hexadecimal string %q", hexString)
}

func Format(value byte) string { return fmt.Sprintf("%02X", value) }
