package hexbyte

import "fmt"

// Read copies hexadecimal tokens into dst. It accepts every value from 00 to FF.
func Read(key string, tokens []string, dst []byte) error {
	if len(tokens) < len(dst) {
		return fmt.Errorf("%s: need %d tokens, got %d", key, len(dst), len(tokens))
	}
	for i := range dst {
		v, err := Parse(tokens[i])
		if err != nil {
			return fmt.Errorf("%s[%d]: %w", key, i, err)
		}
		dst[i] = v
	}
	return nil
}

// Write updates the known bytes. The caller must supply enough space.
func Write(tokens []string, data []byte) {
	for i, value := range data {
		if tokens[i] != "" {
			if old, err := Parse(tokens[i]); err == nil && old == value {
				continue
			}
		}
		tokens[i] = Format(value)
	}
}
