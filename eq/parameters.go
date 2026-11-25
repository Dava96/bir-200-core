// Package eq edits the memory and system equalizers in an IR-200 .alb bank.
package eq

import (
	"fmt"
	"slices"
)

// Parameter identifies one byte in a channel block.
type Parameter int

const (
	Enabled Parameter = iota
	Mode
	LowGain
	HighGain
	ParametricLevel
	LowMidFrequency
	LowMidQ
	LowMidGain
	HighMidFrequency
	HighMidQ
	HighMidGain
	GraphicLevel
	Band31Hz5
	Band63Hz
	Band125Hz
	Band250Hz
	Band500Hz
	Band1kHz
	Band2kHz
	Band4kHz
	Band8kHz
	Band16kHz
	parameterCount
)

const (
	Parametric = 0
	Graphic    = 1
)

var frequencies = []float64{20, 25, 31.5, 40, 50, 63, 80, 100, 125, 160, 200, 250, 315, 400, 500, 630, 800, 1000, 1250, 1600, 2000, 2500, 3150, 4000, 5000, 6300, 8000, 10000, 12500, 16000}
var qFactors = []float64{0.5, 1, 2, 4, 8, 16}

func (p Parameter) choices() []float64 {
	switch p {
	case LowMidFrequency, HighMidFrequency:
		return frequencies
	case LowMidQ, HighMidQ:
		return qFactors
	case Mode, Enabled:
		return []float64{0, 1}
	}
	return nil
}

func (p Parameter) decode(raw byte) (float64, error) {
	if options := p.choices(); options != nil {
		if int(raw) < len(options) {
			return options[raw], nil
		}
	} else if raw <= 40 {
		return float64(raw) - 20, nil
	}
	return 0, fmt.Errorf("unknown EQ value 0x%02X for parameter %d", raw, p)
}

func (p Parameter) encode(value float64) (byte, error) {
	if options := p.choices(); options != nil {
		if i := slices.Index(options, value); i >= 0 {
			return byte(i), nil
		}
	} else if value >= -20 && value <= 20 && float64(int(value)) == value {
		return byte(int(value) + 20), nil
	}
	return 0, fmt.Errorf("unsupported EQ value %g for parameter %d", value, p)
}
