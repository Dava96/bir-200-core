package estimate_test

import (
	"math"
	"testing"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/response"
	"github.com/Dava96/bir-200-core/response/estimate"
)

func TestPatchUsesCurrentSettings(t *testing.T) {
	const (
		referenceGain  = 60
		editedGain     = 90
		referenceLevel = 50
		probeHz        = 1001.2939
		toleranceDB    = 0.001
		minChangeDB    = 0.1
	)
	var amplifier amp.Block
	for parameter, value := range map[amp.Parameter]int{
		amp.ModelType: int(amp.Natural), amp.GainSwitch: int(amp.GainMiddle),
		amp.Gain: referenceGain, amp.Level: referenceLevel, amp.SoloLevel: referenceLevel,
		amp.Bass: referenceLevel, amp.Middle: referenceLevel, amp.Treble: referenceLevel,
	} {
		if err := amplifier.Set(parameter, value); err != nil {
			t.Fatal(err)
		}
	}
	var cabinets cabinet.Block
	cabinets.SetLinked(true)
	if err := cabinets.SetSelection(cabinet.A, cabinet.FirstFactory); err != nil {
		t.Fatal(err)
	}
	if err := cabinets.SetMicLevel(cabinet.A, cabinet.MaxLevel); err != nil {
		t.Fatal(err)
	}

	first, err := estimate.Patch(&amplifier, &cabinets)
	if err != nil {
		t.Fatal(err)
	}
	if err := amplifier.Set(amp.Gain, editedGain); err != nil {
		t.Fatal(err)
	}
	if err := amplifier.SetSoloEnabled(true); err != nil {
		t.Fatal(err)
	}
	second, err := estimate.Patch(&amplifier, &cabinets)
	if err != nil {
		t.Fatal(err)
	}

	atProbe := func(curve response.Curve) float64 {
		t.Helper()
		db, ok := curve.At(probeHz)
		if !ok {
			t.Fatalf("missing calibrated %g Hz point", probeHz)
		}
		return db
	}
	initial := atProbe(first.Amp)
	if math.Abs(atProbe(first.PathB)-initial) > toleranceDB {
		t.Fatal("THRU changed the amp response for channel B")
	}
	if math.Abs(atProbe(first.PathA)-initial-atProbe(first.CabA)) > toleranceDB {
		t.Fatal("combined path did not include the stored channel A response")
	}
	if math.Abs(atProbe(second.Amp)-initial) < minChangeDB {
		t.Fatal("amp response remained unchanged after the settings changed")
	}
}

func TestPatchWithMissingAmpAndUserIR(t *testing.T) {
	var cabinets cabinet.Block
	if err := cabinets.SetSelection(cabinet.A, cabinet.FirstUserImpulseResponse); err != nil {
		t.Fatal(err)
	}
	result, err := estimate.Patch(nil, &cabinets)
	if err != nil {
		t.Fatal(err)
	}
	if result.Amp != nil || result.CabA != nil || result.CabB == nil || result.PathA != nil || result.PathB != nil {
		t.Fatal("expected only the channel B estimate")
	}
}

func TestPatchWithCalibratedAmpAndNoCabinets(t *testing.T) {
	var amplifier amp.Block
	result, err := estimate.Patch(&amplifier, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Amp == nil || result.CabA != nil || result.CabB != nil || result.PathA != nil || result.PathB != nil {
		t.Fatal("expected only the amp estimate")
	}
}

func TestPatchUsesMeasuredLevelOffsets(t *testing.T) {
	const (
		referenceGain  = 60
		referenceLevel = 50
		frequencyHz    = 1001.2939
		toleranceDB    = 0.001
	)
	for _, test := range []struct {
		name       string
		parameter  amp.Parameter
		position   int
		solo       bool
		expectedDB float64
	}{
		{name: "amp level", parameter: amp.Level, position: 25, expectedDB: -15.66},
		{name: "solo level", parameter: amp.SoloLevel, position: 75, solo: true, expectedDB: 5.63},
	} {
		t.Run(test.name, func(t *testing.T) {
			var amplifier amp.Block
			for parameter, value := range map[amp.Parameter]int{
				amp.ModelType: int(amp.Natural), amp.GainSwitch: int(amp.GainMiddle),
				amp.Gain: referenceGain, amp.Level: referenceLevel, amp.SoloLevel: referenceLevel,
				amp.Bass: referenceLevel, amp.Middle: referenceLevel, amp.Treble: referenceLevel,
			} {
				if err := amplifier.Set(parameter, value); err != nil {
					t.Fatal(err)
				}
			}
			if err := amplifier.SetSoloEnabled(test.solo); err != nil {
				t.Fatal(err)
			}
			reference, err := estimate.Patch(&amplifier, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := amplifier.Set(test.parameter, test.position); err != nil {
				t.Fatal(err)
			}
			adjusted, err := estimate.Patch(&amplifier, nil)
			if err != nil {
				t.Fatal(err)
			}
			before, refOK := reference.Amp.At(frequencyHz)
			after, adjustedOK := adjusted.Amp.At(frequencyHz)
			if actual := after - before; !refOK || !adjustedOK || math.Abs(actual-test.expectedDB) > toleranceDB {
				t.Fatalf("measured offset = %.2f dB, want %.2f dB", actual, test.expectedDB)
			}
		})
	}
}
