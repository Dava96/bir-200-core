package amp

// Model identifies the amplifier model. The first byte of PATCH%AMP contains this value.
type Model uint8

const (
	Thru Model = iota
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

func (e *Editor) Model() (Model, error) {
	value, err := e.Value(ModelType)
	return Model(value), err
}

func (e *Editor) SetModel(model Model) error { return e.Set(ModelType, int(model)) }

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
