package hexbyte

import (
	"fmt"

	"github.com/Dava96/bir-200-core/alb"
)

// Read decodes hexadecimal strings into dst. It accepts every value from 00 to FF.
func Read(key alb.BlockKey, hexStrings []string, dst []byte) error {
	if len(hexStrings) < len(dst) {
		return fmt.Errorf("%s: need %d hexadecimal strings, got %d", key, len(dst), len(hexStrings))
	}
	for i := range dst {
		v, err := Parse(hexStrings[i])
		if err != nil {
			return fmt.Errorf("%s[%d]: %w", key, i, err)
		}
		dst[i] = v
	}
	return nil
}

// Write updates the known bytes. The caller must supply enough space.
func Write(hexStrings []string, data []byte) {
	for i, value := range data {
		if hexStrings[i] != "" {
			if old, err := Parse(hexStrings[i]); err == nil && old == value {
				continue
			}
		}
		hexStrings[i] = Format(value)
	}
}
