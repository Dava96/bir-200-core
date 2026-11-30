package eq

import (
	"fmt"
	"slices"
)

// Parameter identifies a per-channel EQ setting.
type Parameter uint8

// Channel settings include the enable and mode controls and the parameters for
// both parametric and graphic equalization.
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

// The two values accepted by the Mode parameter.
const (
	Parametric = 0
	Graphic    = 1
)

const (
	// MinGainDB is the minimum EQ band gain or level in dB.
	MinGainDB = -20
	// MaxGainDB is the maximum EQ band gain or level in dB.
	MaxGainDB      = 20
	gainBias       = -MinGainDB
	maxEncodedGain = MaxGainDB + gainBias
	switchOff      = 0
	switchOn       = 1
)

func decodeChoice[T ~float64](p Parameter, raw byte, options []T) (float64, error) {
	if int(raw) < len(options) {
		return float64(options[raw]), nil
	}
	return 0, fmt.Errorf("unknown EQ value 0x%02X for parameter %d", raw, p)
}

func encodeChoice[T ~float64](p Parameter, value float64, options []T) (byte, error) {
	if i := slices.Index(options, T(value)); i >= 0 {
		return byte(i), nil
	}
	return 0, fmt.Errorf("unsupported EQ value %g for parameter %d", value, p)
}

func (p Parameter) decode(raw byte) (float64, error) {
	switch p {
	case LowMidFrequency, HighMidFrequency:
		return decodeChoice(p, raw, Frequencies())
	case LowMidQ, HighMidQ:
		return decodeChoice(p, raw, QFactors())
	case Mode:
		return decodeChoice(p, raw, []float64{Parametric, Graphic})
	case Enabled:
		return decodeChoice(p, raw, []float64{switchOff, switchOn})
	default:
		if raw <= maxEncodedGain {
			return float64(raw) - gainBias, nil
		}
		return 0, fmt.Errorf("unknown EQ value 0x%02X for parameter %d", raw, p)
	}
}

func (p Parameter) encode(value float64) (byte, error) {
	switch p {
	case LowMidFrequency, HighMidFrequency:
		return encodeChoice(p, value, Frequencies())
	case LowMidQ, HighMidQ:
		return encodeChoice(p, value, QFactors())
	case Mode:
		return encodeChoice(p, value, []float64{Parametric, Graphic})
	case Enabled:
		return encodeChoice(p, value, []float64{switchOff, switchOn})
	default:
		if value >= MinGainDB && value <= MaxGainDB && float64(int(value)) == value {
			return byte(int(value) + gainBias), nil
		}
		return 0, fmt.Errorf("unsupported EQ value %g for parameter %d", value, p)
	}
}

// MidBand identifies the low-mid or high-mid band of the parametric equalizer.
type MidBand uint8

// The two parametric bands with adjustable frequency and Q.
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
		return parameterCount, parameterCount
	}
}
