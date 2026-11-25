package eq

// QFactor is the dimensionless ratio of center frequency to bandwidth.
type QFactor float64

const (
	QFactor0Point5 QFactor = 0.5
	QFactor1       QFactor = 1
	QFactor2       QFactor = 2
	QFactor4       QFactor = 4
	QFactor8       QFactor = 8
	QFactor16      QFactor = 16
)

// QFactors returns the supported Q values in ALB index order.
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
