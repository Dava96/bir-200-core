// Package eq edits patch and global IR-200 equalizers.
//
// Each channel keeps its parametric and graphic settings so a change of mode
// can select either set. The link flag is stored separately from channel A
// and B values. Editing one channel through [Block.Set] leaves the other
// channel's stored values in place.
package eq

import "fmt"

// Block keys for the patch and system equalizers.
const (
	PatchKey  = "PATCH%EQ"
	SystemKey = "SYSTEM%EQ"
	PatchKeyA = PatchKey + "_A"
	PatchKeyB = PatchKey + "_B"
)

// Channel identifies equalizer channel A or B.
type Channel uint8

// The two equalizer channels.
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

// Linked reports the stored A/B link flag.
func (b *Block) Linked() (bool, error) { return decodeLink(b.link) }

// SetLinked changes the link flag. The stored channel values stay separate.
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

// Enabled reports whether the equalizer on ch is on.
func (b *Block) Enabled(ch Channel) (bool, error) {
	value, err := b.Value(ch, Enabled)
	return value == switchOn, err
}

// SetEnabled turns the equalizer on or off for the specified channel.
func (b *Block) SetEnabled(ch Channel, enabled bool) error {
	if enabled {
		return b.Set(ch, Enabled, switchOn)
	}
	return b.Set(ch, Enabled, switchOff)
}
