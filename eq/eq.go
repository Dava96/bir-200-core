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

func (b *Block) Linked() (bool, error) { return decodeLink(b.link) }
func (b *Block) SetLinked(linked bool) error {
	previous, err := b.Linked()
	if err != nil || previous == linked {
		return err
	}
	if linked {
		b.link = switchOn
	} else {
		b.link = switchOff
	}
	return nil
}

func (b *Block) Enabled(ch Channel) (bool, error) {
	value, err := b.Value(ch, Enabled)
	return value == switchOn, err
}

func (b *Block) SetEnabled(ch Channel, enabled bool) error {
	if enabled {
		return b.Set(ch, Enabled, switchOn)
	}
	return b.Set(ch, Enabled, switchOff)
}
