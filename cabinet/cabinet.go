package cabinet

import "fmt"

// Key is the patch key for the shared cabinet settings.
const Key = "PATCH%CAB"

// Bounds for the cabinet adjustment setting.
const (
	MinAdjust      = 0
	MaxAdjust      = 100
	linkOff   byte = 0
	linkOn    byte = 1
)

// OutputMode controls whether the cabinet outputs are mixed or kept separate.
type OutputMode uint8

// The cabinet output mode choices.
const (
	MonoMix OutputMode = iota
	Stereo
)

// Linked reports the stored A/B link state.
func (b Block) Linked() (bool, error) {
	raw := b.data[linkOffset]
	if raw > linkOn {
		return false, fmt.Errorf("%s[%d]: unknown A/B link value 0x%02X", Key, linkOffset, raw)
	}
	return raw == linkOn, nil
}

// SetLinked changes the stored A/B link flag. It leaves the individual channel
// records untouched.
func (b *Block) SetLinked(linked bool) {
	if linked {
		b.data[linkOffset] = linkOn
	} else {
		b.data[linkOffset] = linkOff
	}
}

// OutputMode returns the current cabinet output mode.
func (b Block) OutputMode() (OutputMode, error) {
	mode := OutputMode(b.data[outputModeOffset])
	if mode > Stereo {
		return 0, fmt.Errorf("%s[%d]: unknown output mode 0x%02X", Key, outputModeOffset, mode)
	}
	return mode, nil
}

// SetOutputMode changes the cabinet output mode to MonoMix or Stereo.
func (b *Block) SetOutputMode(mode OutputMode) error {
	if mode > Stereo {
		return fmt.Errorf("%s[%d]: unknown output mode 0x%02X", Key, outputModeOffset, mode)
	}
	b.data[outputModeOffset] = byte(mode)
	return nil
}

// Adjust returns the cabinet adjustment value.
func (b Block) Adjust() (uint8, error) {
	raw := b.data[adjustOffset]
	if raw > MaxAdjust {
		return 0, fmt.Errorf("%s[%d]: unsupported adjust byte 0x%02X", Key, adjustOffset, raw)
	}
	return raw, nil
}

// SetAdjust writes a cabinet adjustment value from 0 through 100.
func (b *Block) SetAdjust(value int) error {
	if value < MinAdjust || value > MaxAdjust {
		return fmt.Errorf("%s[%d]: adjust %d outside %d..%d", Key, adjustOffset, value, MinAdjust, MaxAdjust)
	}
	b.data[adjustOffset] = byte(value)
	return nil
}
