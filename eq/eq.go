package eq

import (
	"fmt"

	"github.com/Dava96/bir-200-core/alb"
)

// PresetKey and SystemKey identify the preset EQ block and the system EQ block.
// The key for each channel ends in _A or _B.
const (
	PresetKey  alb.BlockKey = "PATCH%EQ"
	SystemKey alb.BlockKey = "SYSTEM%EQ"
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
