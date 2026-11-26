package amp

// GainSetting selects the low, middle, or high gain setting.
type GainSetting uint8

const (
	GainLow GainSetting = iota
	GainMiddle
	GainHigh
)

func (e *Editor) GainSetting() (GainSetting, error) {
	value, err := e.Value(GainSwitch)
	return GainSetting(value), err
}

func (e *Editor) SetGainSetting(setting GainSetting) error { return e.Set(GainSwitch, int(setting)) }
