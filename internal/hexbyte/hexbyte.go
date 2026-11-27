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

var uppercaseHex = func() string {
	const digits = "0123456789ABCDEF"
	var pairs [len(digits) * len(digits) * hexDigitsPerByte]byte
	for high := range len(digits) {
		for low := range len(digits) {
			i := (high*len(digits) + low) * hexDigitsPerByte
			pairs[i], pairs[i+1] = digits[high], digits[low]
		}
	}
	return string(pairs[:])
}()

func Format(value byte) string {
	i := int(value) * hexDigitsPerByte
	return uppercaseHex[i : i+hexDigitsPerByte]
}
