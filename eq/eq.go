package eq

import "fmt"

const (
	PatchKey  = "PATCH%EQ"
	SystemKey = "SYSTEM%EQ"
	PatchKeyA = PatchKey + "_A"
	PatchKeyB = PatchKey + "_B"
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
