package eq

// Frequency is the center frequency of a parametric EQ band, in hertz.
type Frequency float64

// QFactor is the dimensionless ratio of center frequency to bandwidth.
type QFactor float64

const (
	Freq20Hz       Frequency = 20
	Freq25Hz       Frequency = 25
	Freq31Point5Hz Frequency = 31.5
	Freq40Hz       Frequency = 40
	Freq50Hz       Frequency = 50
	Freq63Hz       Frequency = 63
	Freq80Hz       Frequency = 80
	Freq100Hz      Frequency = 100
	Freq125Hz      Frequency = 125
	Freq160Hz      Frequency = 160
	Freq200Hz      Frequency = 200
	Freq250Hz      Frequency = 250
	Freq315Hz      Frequency = 315
	Freq400Hz      Frequency = 400
	Freq500Hz      Frequency = 500
	Freq630Hz      Frequency = 630
	Freq800Hz      Frequency = 800
	Freq1000Hz     Frequency = 1000
	Freq1250Hz     Frequency = 1250
	Freq1600Hz     Frequency = 1600
	Freq2000Hz     Frequency = 2000
	Freq2500Hz     Frequency = 2500
	Freq3150Hz     Frequency = 3150
	Freq4000Hz     Frequency = 4000
	Freq5000Hz     Frequency = 5000
	Freq6300Hz     Frequency = 6300
	Freq8000Hz     Frequency = 8000
	Freq10000Hz    Frequency = 10000
	Freq12500Hz    Frequency = 12500
	Freq16000Hz    Frequency = 16000
)

const (
	QFactor0Point5 QFactor = 0.5
	QFactor1       QFactor = 1
	QFactor2       QFactor = 2
	QFactor4       QFactor = 4
	QFactor8       QFactor = 8
	QFactor16      QFactor = 16
)

// Frequencies returns the supported center frequencies in ALB index order.
func Frequencies() []Frequency {
	return []Frequency{
		Freq20Hz, Freq25Hz, Freq31Point5Hz, Freq40Hz, Freq50Hz,
		Freq63Hz, Freq80Hz, Freq100Hz, Freq125Hz, Freq160Hz,
		Freq200Hz, Freq250Hz, Freq315Hz, Freq400Hz, Freq500Hz,
		Freq630Hz, Freq800Hz, Freq1000Hz, Freq1250Hz, Freq1600Hz,
		Freq2000Hz, Freq2500Hz, Freq3150Hz, Freq4000Hz, Freq5000Hz,
		Freq6300Hz, Freq8000Hz, Freq10000Hz, Freq12500Hz, Freq16000Hz,
	}
}

// QFactors returns the supported Q values in ALB index order.
func QFactors() []QFactor {
	return []QFactor{QFactor0Point5, QFactor1, QFactor2, QFactor4, QFactor8, QFactor16}
}

// MidBand selects a parametric EQ band.
type MidBand uint8

const (
	LowMid MidBand = iota
	HighMid
)

func (b MidBand) parameters() (frequency, q Parameter) {
	switch b {
	case LowMid:
		return LowMidFrequency, LowMidQ
	case HighMid:
		return HighMidFrequency, HighMidQ
	default:
		return parameterCount, parameterCount // rejected by Editor.validate
	}
}

func (e *Editor) SetFrequency(ch Channel, band MidBand, hz Frequency) error {
	p, _ := band.parameters()
	return e.Set(ch, p, float64(hz))
}

func (e *Editor) Frequency(ch Channel, band MidBand) (Frequency, error) {
	p, _ := band.parameters()
	value, err := e.Value(ch, p)
	return Frequency(value), err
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
