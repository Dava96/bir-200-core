package eq

// Frequency is the center frequency of a parametric EQ band in hertz.
type Frequency float64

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

// Frequencies returns the permitted center frequencies. The byte in the .alb file is the index into this list.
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

func (e *Editor) SetFrequency(ch Channel, band MidBand, hz Frequency) error {
	p, _ := band.parameters()
	return e.Set(ch, p, float64(hz))
}

func (e *Editor) Frequency(ch Channel, band MidBand) (Frequency, error) {
	p, _ := band.parameters()
	value, err := e.Value(ch, p)
	return Frequency(value), err
}

func (b *Block) SetFrequency(ch Channel, band MidBand, hz Frequency) error {
	p, _ := band.parameters()
	return b.Set(ch, p, float64(hz))
}

func (b *Block) Frequency(ch Channel, band MidBand) (Frequency, error) {
	p, _ := band.parameters()
	value, err := b.Value(ch, p)
	return Frequency(value), err
}
