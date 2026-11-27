package amp

// GainSetting is the low, middle, or high gain switch position.
type GainSetting uint8

// The gain switch positions in increasing order.
const (
	GainLow GainSetting = iota
	GainMiddle
	GainHigh
)

// GainSetting returns the gain switch position independently of the gain knob.
func (b *Block) GainSetting() (GainSetting, error) {
	value, err := b.Value(GainSwitch)
	return GainSetting(value), err
}

// SetGainSetting changes the gain switch position without changing the gain value.
func (b *Block) SetGainSetting(setting GainSetting) error { return b.Set(GainSwitch, int(setting)) }
