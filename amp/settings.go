package amp

// AmpModel identifies the amplifier model. The first byte of PATCH%AMP contains this value.
type AmpModel uint8

const (
	Thru AmpModel = iota
	Natural
	JC120
	TwinCombo
	DiamondAmp
	TweedCombo
	XHiGain
	BritishStack
	BgrUbMetal
	NaturalBass
	XDriveBass
	ConcertBass
)

func (e *Editor) Model() (AmpModel, error) {
	value, err := e.Value(ModelType)
	return AmpModel(value), err
}

func (e *Editor) SetModel(model AmpModel) error { return e.Set(ModelType, int(model)) }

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
