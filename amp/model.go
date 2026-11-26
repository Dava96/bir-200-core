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

func (b *Block) Model() (Model, error) {
	value, err := b.Value(ModelType)
	return Model(value), err
}

func (b *Block) SetModel(model Model) error { return b.Set(ModelType, int(model)) }
