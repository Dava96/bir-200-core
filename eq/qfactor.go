package eq

// QFactor is a dimensionless setting for the width of a parametric filter.
type QFactor float64

// The Q values supported by the device.
const (
	QFactor0Point5 QFactor = 0.5
	QFactor1       QFactor = 1
	QFactor2       QFactor = 2
	QFactor4       QFactor = 4
	QFactor8       QFactor = 8
	QFactor16      QFactor = 16
)

// QFactors returns the available Q values in ascending order in a fresh slice.
func QFactors() []QFactor {
	return []QFactor{QFactor0Point5, QFactor1, QFactor2, QFactor4, QFactor8, QFactor16}
}

// SetQFactor sets the Q of a parametric mid band to a value from QFactors.
func (b *Block) SetQFactor(ch Channel, band MidBand, q QFactor) error {
	_, p := band.parameters()
	return b.Set(ch, p, float64(q))
}

// QFactor reads the Q of the requested parametric mid band.
func (b *Block) QFactor(ch Channel, band MidBand) (QFactor, error) {
	_, p := band.parameters()
	value, err := b.Value(ch, p)
	return QFactor(value), err
}
