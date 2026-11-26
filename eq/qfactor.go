package eq

// QFactor is the ratio of center frequency to bandwidth. This ratio has no units.
type QFactor float64

const (
	QFactor0Point5 QFactor = 0.5
	QFactor1       QFactor = 1
	QFactor2       QFactor = 2
	QFactor4       QFactor = 4
	QFactor8       QFactor = 8
	QFactor16      QFactor = 16
)

// QFactors returns the permitted Q factors. The byte in the .alb file is the index into this list.
func QFactors() []QFactor {
	return []QFactor{QFactor0Point5, QFactor1, QFactor2, QFactor4, QFactor8, QFactor16}
}

func (e *Editor) SetQFactor(ch Channel, band MidBand, q QFactor) error {
	_, p := band.parameters()
	return e.Set(ch, p, float64(q))
}

func (e *Editor) QFactor(ch Channel, band MidBand) (QFactor, error) {
	_, p := band.parameters()
	value, err := e.Value(ch, p)
	return QFactor(value), err
}

func (b *Block) SetQFactor(ch Channel, band MidBand, q QFactor) error {
	_, p := band.parameters()
	return b.Set(ch, p, float64(q))
}

func (b *Block) QFactor(ch Channel, band MidBand) (QFactor, error) {
	_, p := band.parameters()
	value, err := b.Value(ch, p)
	return QFactor(value), err
}
