// Package hexbyte converts a byte to or from two hexadecimal digits in an .alb file.
package hexbyte

import (
	"fmt"
	"strconv"
)

func Parse(hexString string) (byte, error) {
	if len(hexString) == 2 {
		n, err := strconv.ParseUint(hexString, 16, 8)
		if err == nil {
			return byte(n), nil
		}
	}
	return 0, fmt.Errorf("invalid hexadecimal string %q", hexString)
}

func Format(value byte) string { return fmt.Sprintf("%02X", value) }
