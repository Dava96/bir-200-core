package patchroundtrip

import (
	"slices"
	"strconv"
	"time"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

const (
	standardLevelMax    = 100
	ampLastModel        = 11
	ampGainMax          = 120
	ampLastGainMode     = 2
	loopLevelMax        = 200
	loopLastMode        = 3
	cabinetAdjustOffset = 2
	ambienceTimeOffset  = 2
	ambienceToneOffset  = 3
	ambienceLevelOffset = 4
	ambienceLastType    = 3
	ambienceMaxTicks    = 100
	eqBias              = 20
	toneBias            = 50
	ambienceStepMS      = 100
	nibbleBits          = 4
	nibbleMask          = 0x0F
)

type control struct {
	id, block     string
	offset, width int
	values        []float64
	raw           func(float64) int
	set           func(*bank.Patch, float64) error
}

func span(minimum, maximum int) []float64 {
	values := make([]float64, 0, maximum-minimum+1)
	for n := minimum; n <= maximum; n++ {
		values = append(values, float64(n))
	}
	return values
}

func integer(v float64) int { return int(v) }

func direct(id, block string, offset int, values []float64, set func(*bank.Patch, float64) error) control {
	return control{id: id, block: block, offset: offset, width: 1, values: values, raw: integer, set: set}
}

func indexed(c control) control {
	c.raw = func(v float64) int {
		index := slices.Index(c.values, v)
		if index < 0 {
			panic("unknown test value")
		}
		return index
	}
	return c
}

func biased(c control, bias int) control {
	c.raw = func(v float64) int { return int(v) + bias }
	return c
}

func spans() (levels, toggle []float64) { return span(0, standardLevelMax), span(0, 1) }

type amplifierField struct {
	id        string
	parameter amp.Parameter
	values    []float64
}

func amplifier() []control {
	levels, toggle := spans()
	return buildAmplifierControls([]amplifierField{
		{"model", amp.ModelType, span(0, ampLastModel)}, {"gain", amp.Gain, span(0, ampGainMax)}, {"level", amp.Level, levels},
		{"bass", amp.Bass, levels}, {"middle", amp.Middle, levels}, {"treble", amp.Treble, levels}, {"gainMode", amp.GainSwitch, span(0, ampLastGainMode)},
		{"solo", amp.SoloSwitch, toggle}, {"soloLevel", amp.SoloLevel, levels},
	})
}

func buildAmplifierControls(fields []amplifierField) []control {
	out := make([]control, 0, len(fields))
	for offset, field := range fields {
		out = append(out, direct(field.id, amp.Key, offset, field.values, func(p *bank.Patch, v float64) error {
			return p.Amp().Set(field.parameter, int(v))
		}))
	}
	return out
}

func noise() []control {
	levels, _ := spans()
	return []control{
		direct("threshold", noisesuppressor.Key, 0, levels, func(p *bank.Patch, v float64) error {
			return p.NoiseSuppressor().Set(noisesuppressor.Threshold, int(v))
		}),
		direct("release", noisesuppressor.Key, 1, levels, func(p *bank.Patch, v float64) error {
			return p.NoiseSuppressor().Set(noisesuppressor.Release, int(v))
		}),
	}
}

type loopField struct {
	id        string
	parameter sendreturn.Parameter
	values    []float64
	width     int
}

func effectsLoop() []control {
	levels, toggle := spans()
	loopLevels := span(0, loopLevelMax)
	return buildLoopControls([]loopField{
		{"enabled", sendreturn.Switch, toggle, 1},
		{"mode", sendreturn.LoopMode, span(0, loopLastMode), 1},
		{"sendLevel", sendreturn.SendLevel, loopLevels, 2},
		{"returnLevel", sendreturn.ReturnLevel, loopLevels, 2},
		{"adjust", sendreturn.Adjust, levels, 1},
		{"position", sendreturn.LoopPosition, toggle, 1},
	})
}

func buildLoopControls(fields []loopField) []control {
	out := make([]control, 0, len(fields))
	offset := 0
	for _, field := range fields {
		c := direct(field.id, sendreturn.Key, offset, field.values, func(p *bank.Patch, v float64) error {
			return p.SendReturn().Set(field.parameter, int(v))
		})
		c.width = field.width
		out = append(out, c)
		offset += field.width
	}
	return out
}

func cabinets(file *backup.File) []control {
	levels, toggle := spans()
	choices := availableCabinetSelections(file)
	out := []control{
		direct("linked", cabinet.Key, 0, toggle, func(p *bank.Patch, v float64) error {
			p.Cabinet().SetLinked(v != 0)
			return nil
		}),
		direct("outputMode", cabinet.Key, 1, toggle, func(p *bank.Patch, v float64) error {
			return p.Cabinet().SetOutputMode(cabinet.OutputMode(v))
		}),
		direct("adjust", cabinet.Key, cabinetAdjustOffset, levels, func(p *bank.Patch, v float64) error {
			return p.Cabinet().SetAdjust(int(v))
		}),
	}
	out = append(out, cabinetChannelControls(cabinet.A, "a", cabinet.KeyA, choices, levels)...)
	return append(out, cabinetChannelControls(cabinet.B, "b", cabinet.KeyB, choices, levels)...)
}

func availableCabinetSelections(file *backup.File) []float64 {
	const lastBuiltIn = 155
	const firstUserIR = 209
	choices := span(0, lastBuiltIn)
	for index, slot := range file.ImpulseResponseData {
		if slot != nil {
			choices = append(choices, float64(firstUserIR+index))
		}
	}
	return choices
}

func cabinetChannelControls(channel cabinet.Channel, side, block string, choices, levels []float64) []control {
	selection := direct(side+".selection", block, 0, choices, func(p *bank.Patch, v float64) error {
		return p.Cabinet().SetSelection(channel, cabinet.Selection(v))
	})
	selection.width = 4
	return []control{
		selection,
		direct(side+".micLevel", block, selection.width, levels, func(p *bank.Patch, v float64) error {
			return p.Cabinet().SetMicLevel(channel, int(v))
		}),
		direct(side+".directMix", block, selection.width+1, levels, func(p *bank.Patch, v float64) error {
			return p.Cabinet().SetDirectMix(channel, int(v))
		}),
	}
}

func equalizer() []control {
	out := []control{direct("linked", eq.PatchKey, 0, span(0, 1), func(p *bank.Patch, v float64) error {
		return p.EQ().SetLinked(v != 0)
	})}
	ids := equalizerControlIDs()
	out = append(out, equalizerChannelControls(eq.A, "a", eq.PatchKeyA, ids)...)
	return append(out, equalizerChannelControls(eq.B, "b", eq.PatchKeyB, ids)...)
}

func equalizerControlIDs() []string {
	ids := []string{"enabled", "graphic", "lowGain", "highGain", "parametricLevel", "lowMidFrequency", "lowMidQ", "lowMidGain", "highMidFrequency", "highMidQ", "highMidGain", "graphicLevel"}
	for i := range 10 {
		ids = append(ids, "band"+strconv.Itoa(i))
	}
	return ids
}

func equalizerChannelControls(channel eq.Channel, side, block string, ids []string) []control {
	_, toggle := spans()
	gains := span(-eqBias, eqBias)
	frequencies := []float64{20, 25, 31.5, 40, 50, 63, 80, 100, 125, 160, 200, 250, 315, 400, 500, 630, 800, 1000, 1250, 1600, 2000, 2500, 3150, 4000, 5000, 6300, 8000, 10000, 12500, 16000}
	q := []float64{0.5, 1, 2, 4, 8, 16}
	parameters := []eq.Parameter{
		eq.Enabled, eq.Mode, eq.LowGain, eq.HighGain, eq.ParametricLevel,
		eq.LowMidFrequency, eq.LowMidQ, eq.LowMidGain, eq.HighMidFrequency, eq.HighMidQ, eq.HighMidGain,
		eq.GraphicLevel, eq.Band31Hz5, eq.Band63Hz, eq.Band125Hz, eq.Band250Hz, eq.Band500Hz,
		eq.Band1kHz, eq.Band2kHz, eq.Band4kHz, eq.Band8kHz, eq.Band16kHz,
	}
	out := make([]control, 0, len(ids))
	for offset, id := range ids {
		parameter := parameters[offset]
		c := direct(side+"."+id, block, offset, gains, func(p *bank.Patch, v float64) error {
			return p.EQ().Set(channel, parameter, v)
		})
		switch parameter {
		case eq.Enabled, eq.Mode:
			c.values = toggle
		case eq.LowMidFrequency, eq.HighMidFrequency:
			c.values = frequencies
			c = indexed(c)
		case eq.LowMidQ, eq.HighMidQ:
			c.values = q
			c = indexed(c)
		default:
			c = biased(c, eqBias)
		}
		out = append(out, c)
	}
	return out
}

func ambienceDurationsMS() []float64 {
	values := span(1, ambienceMaxTicks)
	for i := range values {
		values[i] *= ambienceStepMS
	}
	return values
}

func reverb() []control {
	levels, toggle := spans()
	duration := direct("timeMs", ambience.Key, ambienceTimeOffset, ambienceDurationsMS(), func(p *bank.Patch, v float64) error {
		return p.Ambience().SetTime(time.Duration(v) * time.Millisecond)
	})

	duration.raw = func(v float64) int { return int(v) / ambienceStepMS }
	return []control{
		direct("mode", ambience.Key, 0, toggle, func(p *bank.Patch, v float64) error {
			return p.Ambience().SetMode(ambience.Mode(v))
		}),
		direct("type", ambience.Key, 1, span(0, ambienceLastType), func(p *bank.Patch, v float64) error {
			return p.Ambience().SetType(ambience.ReverbType(v))
		}),
		duration,
		biased(direct("tone", ambience.Key, ambienceToneOffset, span(-toneBias, toneBias), func(p *bank.Patch, v float64) error {
			return p.Ambience().SetTone(int(v))
		}), toneBias),
		direct("effectLevel", ambience.Key, ambienceLevelOffset, levels, func(p *bank.Patch, v float64) error {
			return p.Ambience().SetEffectLevel(int(v))
		}),
	}
}
