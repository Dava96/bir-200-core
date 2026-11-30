// Package signalchain resolves audio routing for an IR-200 patch.
package signalchain

import (
	"fmt"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// Channels is the number of signal paths at a point in the chain.
type Channels uint8

const (
	// Mono is one signal path.
	Mono Channels = 1
	// Dual is two signal paths, A and B.
	Dual Channels = 2
)

// Settings holds the patch values that determine signal routing.
type Settings struct {
	CabinetOutput cabinet.OutputMode
	LoopPosition  sendreturn.Position
	LoopMode      sendreturn.SignalMode
	LoopEnabled   bool
	AmbienceMode  ambience.Mode
}

// Loop describes the signal paths at the effects loop and its return jack.
// Return is the configured channel count even when the loop is bypassed.
// The send is always mono. DirectMix is true when dry audio mixes with the return.
type Loop struct {
	Input     Channels
	Output    Channels
	Return    Channels
	DirectMix bool
}

// Route describes the patch paths from the effects loop through ambience.
// EQOutput is the channel count after applying the cabinet output mode.
type Route struct {
	Loop          Loop
	EQOutput      Channels
	AmbienceInput Channels
}

// Resolve returns the routing for settings, including bypass when the loop is off.
// The routing follows the memory signal flow in the IR-200 Sound List, page 8.
// Resolve returns an error for unsupported setting values.
func Resolve(settings Settings) (Route, error) {
	eqOutput := Dual
	switch settings.CabinetOutput {
	case cabinet.Stereo:
	case cabinet.MonoMix:
		eqOutput = Mono
	default:
		return Route{}, fmt.Errorf("unsupported cabinet output mode %d", settings.CabinetOutput)
	}

	postEQ := settings.LoopPosition == sendreturn.PostEQ
	if !postEQ && settings.LoopPosition != sendreturn.PreCab {
		return Route{}, fmt.Errorf("unsupported effects loop position %d", settings.LoopPosition)
	}

	loop := Loop{Input: Mono, Return: Mono}
	switch settings.LoopMode {
	case sendreturn.NormalMono:
	case sendreturn.NormalStereo:
		loop.Return = Dual
	case sendreturn.DirectMixMono:
		loop.DirectMix = settings.LoopEnabled
	case sendreturn.DirectMixStereo:
		loop.Return = Dual
		loop.DirectMix = settings.LoopEnabled
	default:
		return Route{}, fmt.Errorf("unsupported effects loop mode %d", settings.LoopMode)
	}

	if postEQ && (!settings.LoopEnabled || loop.DirectMix) {
		loop.Input = eqOutput
	}
	loop.Output = loop.Input
	if settings.LoopEnabled && loop.Return == Dual {
		loop.Output = Dual
	}

	ambienceInput := eqOutput
	if postEQ && settings.LoopEnabled {
		ambienceInput = Dual
	}
	switch settings.AmbienceMode {
	case ambience.Stereo:
	case ambience.DualMono:
		ambienceInput = Dual
	default:
		return Route{}, fmt.Errorf("unsupported ambience mode %d", settings.AmbienceMode)
	}
	return Route{Loop: loop, EQOutput: eqOutput, AmbienceInput: ambienceInput}, nil
}
