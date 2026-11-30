package signalchain_test

import (
	"fmt"
	"testing"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/sendreturn"
	"github.com/Dava96/bir-200-core/signalchain"
)

func TestRoutingMatchesSoundList(t *testing.T) {
	const mono, dual = signalchain.Mono, signalchain.Dual
	for _, tc := range []struct {
		name     string
		cabinet  cabinet.OutputMode
		position sendreturn.Position
		eq       signalchain.Channels
		ambience signalchain.Channels
		modes    [4]signalchain.Loop
	}{
		{"stereo/pre cab", cabinet.Stereo, sendreturn.PreCab, dual, dual, [4]signalchain.Loop{
			{Input: mono, Output: mono, Return: mono},
			{Input: mono, Output: dual, Return: dual},
			{Input: mono, Output: mono, Return: mono, DirectMix: true},
			{Input: mono, Output: dual, Return: dual, DirectMix: true},
		}},
		{"stereo/post EQ", cabinet.Stereo, sendreturn.PostEQ, dual, dual, [4]signalchain.Loop{
			{Input: mono, Output: mono, Return: mono},
			{Input: mono, Output: dual, Return: dual},
			{Input: dual, Output: dual, Return: mono, DirectMix: true},
			{Input: dual, Output: dual, Return: dual, DirectMix: true},
		}},
		{"mono mix/pre cab", cabinet.MonoMix, sendreturn.PreCab, mono, mono, [4]signalchain.Loop{
			{Input: mono, Output: mono, Return: mono},
			{Input: mono, Output: dual, Return: dual},
			{Input: mono, Output: mono, Return: mono, DirectMix: true},
			{Input: mono, Output: dual, Return: dual, DirectMix: true},
		}},
		{"mono mix/post EQ", cabinet.MonoMix, sendreturn.PostEQ, mono, dual, [4]signalchain.Loop{
			{Input: mono, Output: mono, Return: mono},
			{Input: mono, Output: dual, Return: dual},
			{Input: mono, Output: mono, Return: mono, DirectMix: true},
			{Input: mono, Output: dual, Return: dual, DirectMix: true},
		}},
	} {
		for i, mode := range [...]sendreturn.SignalMode{
			sendreturn.NormalMono, sendreturn.NormalStereo, sendreturn.DirectMixMono, sendreturn.DirectMixStereo,
		} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, mode), func(t *testing.T) {
				settings := signalchain.Settings{
					CabinetOutput: tc.cabinet, LoopPosition: tc.position, LoopMode: mode,
					LoopEnabled: true, AmbienceMode: ambience.Stereo,
				}
				requireRoute(t, settings, signalchain.Route{
					Loop: tc.modes[i], EQOutput: tc.eq, AmbienceInput: tc.ambience,
				})
				settings.LoopEnabled = false
				bypass := mono
				if tc.position == sendreturn.PostEQ {
					bypass = tc.eq
				}
				loop := signalchain.Loop{Input: bypass, Output: bypass, Return: tc.modes[i].Return}
				requireRoute(t, settings, signalchain.Route{Loop: loop, EQOutput: tc.eq, AmbienceInput: tc.eq})
				settings.AmbienceMode = ambience.DualMono
				requireRoute(t, settings, signalchain.Route{Loop: loop, EQOutput: tc.eq, AmbienceInput: dual})
			})
		}
	}
}

func TestRoutingRejectsUnknownSettings(t *testing.T) {
	for _, settings := range []signalchain.Settings{
		{CabinetOutput: cabinet.Stereo + 1},
		{LoopPosition: sendreturn.PostEQ + 1},
		{LoopMode: sendreturn.DirectMixStereo + 1},
		{AmbienceMode: ambience.DualMono + 1},
	} {
		if _, err := signalchain.Resolve(settings); err == nil {
			t.Errorf("Resolve(%+v) accepted an unknown setting", settings)
		}
	}
}

func requireRoute(t *testing.T, settings signalchain.Settings, want signalchain.Route) {
	t.Helper()
	got, err := signalchain.Resolve(settings)
	if err != nil || got != want {
		t.Fatalf("Resolve(%+v) = %+v, %v, want %+v", settings, got, err, want)
	}
}
