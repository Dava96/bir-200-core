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

const (
	freq20Hz       = 20
	freq25Hz       = 25
	freq31Point5Hz = 31.5
	freq40Hz       = 40
	freq50Hz       = 50
	freq63Hz       = 63
	freq80Hz       = 80
	freq100Hz      = 100
	freq125Hz      = 125
	freq160Hz      = 160
	freq200Hz      = 200
	freq250Hz      = 250
	freq315Hz      = 315
	freq400Hz      = 400
	freq500Hz      = 500
	freq630Hz      = 630
	freq800Hz      = 800
	freq1000Hz     = 1000
	freq1250Hz     = 1250
	freq1600Hz     = 1600
	freq2000Hz     = 2000
	freq2500Hz     = 2500
	freq3150Hz     = 3150
	freq4000Hz     = 4000
	freq5000Hz     = 5000
	freq6300Hz     = 6300
	freq8000Hz     = 8000
	freq10000Hz    = 10000
	freq12500Hz    = 12500
	freq16000Hz    = 16000
)

const (
	qFactor0Point5 = 0.5
	qFactor1       = 1
	qFactor2       = 2
	qFactor4       = 4
	qFactor8       = 8
	qFactor16      = 16
)

// Choice indices are the stored ALB bytes. Keep the values in wire order.
func (p Parameter) choices() []float64 {
	switch p {
	case LowMidFrequency, HighMidFrequency:
		return []float64{
			freq20Hz, freq25Hz, freq31Point5Hz, freq40Hz, freq50Hz,
			freq63Hz, freq80Hz, freq100Hz, freq125Hz, freq160Hz,
			freq200Hz, freq250Hz, freq315Hz, freq400Hz, freq500Hz,
			freq630Hz, freq800Hz, freq1000Hz, freq1250Hz, freq1600Hz,
			freq2000Hz, freq2500Hz, freq3150Hz, freq4000Hz, freq5000Hz,
			freq6300Hz, freq8000Hz, freq10000Hz, freq12500Hz, freq16000Hz,
		}
	case LowMidQ, HighMidQ:
		return []float64{qFactor0Point5, qFactor1, qFactor2, qFactor4, qFactor8, qFactor16}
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
