package eq

import "fmt"

// PatchKey and SystemKey identify the memory EQ block and the system EQ block.
// The key for each channel ends in _A or _B.
const (
	PatchKey  = "PATCH%EQ"
	SystemKey = "SYSTEM%EQ"
)

type Channel uint8

const (
	A Channel = iota
	B
)

func decodeLink(raw byte) (bool, error) {
	if raw > switchOn {
		return false, fmt.Errorf("unknown EQ link value 0x%02X", raw)
	}
	return raw == switchOn, nil
}
