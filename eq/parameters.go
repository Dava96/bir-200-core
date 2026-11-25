// Package eq edits the memory and system equalizers in an IR-200 .alb bank.
package eq

import (
	"fmt"
	"slices"
)

// Parameter identifies one byte in a channel block.
type Parameter uint8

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

const (
	minGainDB      = -20
	maxGainDB      = 20
	gainBias       = -minGainDB
	maxEncodedGain = maxGainDB + gainBias
	switchOff      = 0
	switchOn       = 1
)

// Choice indices are the stored ALB bytes. Keep the values in wire order.
func (p Parameter) choices() []float64 {
	switch p {
	case LowMidFrequency, HighMidFrequency:
		return []float64{
			20, 25, 31.5, 40, 50, 63, 80, 100, 125, 160,
			200, 250, 315, 400, 500, 630, 800, 1000, 1250, 1600,
			2000, 2500, 3150, 4000, 5000, 6300, 8000, 10000, 12500, 16000,
		}
	case LowMidQ, HighMidQ:
		return []float64{0.5, 1, 2, 4, 8, 16}
	case Mode:
		return []float64{Parametric, Graphic}
	case Enabled:
		return []float64{switchOff, switchOn}
	default:
		// The remaining validated offsets are whole-decibel gains and levels.
		return nil
	}
}

func (p Parameter) decode(raw byte) (float64, error) {
	if options := p.choices(); options != nil {
		if int(raw) < len(options) {
			return options[raw], nil
		}
	} else if raw <= maxEncodedGain {
		return float64(raw) - gainBias, nil
	}
	return 0, fmt.Errorf("unknown EQ value 0x%02X for parameter %d", raw, p)
}

func (p Parameter) encode(value float64) (byte, error) {
	if options := p.choices(); options != nil {
		if i := slices.Index(options, value); i >= 0 {
			return byte(i), nil
		}
	} else if value >= minGainDB && value <= maxGainDB && float64(int(value)) == value {
		return byte(int(value) + gainBias), nil
	}
	return 0, fmt.Errorf("unsupported EQ value %g for parameter %d", value, p)
}
