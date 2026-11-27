package amp

// Model identifies an amplifier model, including bypass.
type Model uint8

// The amp model choices supported by the IR-200.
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

// Model returns the amplifier selected for the patch.
func (b *Block) Model() (Model, error) {
	value, err := b.Value(ModelType)
	return Model(value), err
}

// SetModel chooses the amplifier model.
func (b *Block) SetModel(model Model) error { return b.Set(ModelType, int(model)) }
