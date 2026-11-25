// Package hexbyte handles the two-digit hexadecimal strings in .alb blocks.
package hexbyte

import (
	"fmt"
	"strconv"
)

func Parse(token string) (byte, error) {
	if len(token) == 2 {
		n, err := strconv.ParseUint(token, 16, 8)
		if err == nil {
			return byte(n), nil
		}
	}
	return 0, fmt.Errorf("invalid hex byte %q", token)
}

func Format(value byte) string { return fmt.Sprintf("%02X", value) }
