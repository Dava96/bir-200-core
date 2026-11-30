package patchroundtrip

import (
	"fmt"
	"strings"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/externalctl"
	"github.com/Dava96/bir-200-core/ir"
	"github.com/Dava96/bir-200-core/ir/wav"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/onboardfootswitch"
	"github.com/Dava96/bir-200-core/sendreturn"
	"github.com/Dava96/bir-200-core/system"
)

const (
	eqGainZero           = "14"
	ambienceMinimumTicks = "01"
)

func Fixture(populatedSlots bool) (*backup.File, error) {
	file := &backup.File{
		Device: "IR-200", FormatRevision: "0000",
		System:              system.Settings{"SETUP%COM": {"00", "00"}},
		UserPatch:           make([]bank.EncodedBlocks, system.MaxMemory),
		ImpulseResponseData: make([]ir.Slot, ir.SlotCount),
	}
	for i := range file.UserPatch {
		record := bank.EncodedBlocks{
			bank.NameKey:               make([]string, bank.NameSize),
			bank.InputKey:              {"01"},
			eq.PatchKey:                {"00"},
			"PATCH%ROUNDTRIP_SENTINEL": {"5A"},
		}
		for key, width := range map[string]int{
			amp.Key: amp.BlockSize, cabinet.Key: cabinet.BlockSize,
			cabinet.KeyA: cabinet.ChannelSize, cabinet.KeyB: cabinet.ChannelSize,
			eq.PatchKeyA: eq.ChannelSize, eq.PatchKeyB: eq.ChannelSize,
			expression.Key: expression.BlockSize, ambience.Key: ambience.BlockSize,
			noisesuppressor.Key: noisesuppressor.BlockSize, sendreturn.Key: sendreturn.BlockSize,
			onboardfootswitch.DownKey: assignment.BlockSize, onboardfootswitch.UpKey: assignment.BlockSize,
			externalctl.CTL1Key: assignment.BlockSize, externalctl.CTL2Key: assignment.BlockSize,
		} {
			record[key] = strings.Fields(strings.Repeat("00 ", width))
		}
		name := fmt.Sprintf("%-*s", bank.NameSize, fmt.Sprintf("Test %03d", i+1))
		for offset, b := range []byte(name) {
			record[bank.NameKey][offset] = fmt.Sprintf("%02X", b)
		}
		for _, key := range []string{eq.PatchKeyA, eq.PatchKeyB} {
			for _, parameter := range []eq.Parameter{eq.LowGain, eq.HighGain, eq.ParametricLevel, eq.LowMidGain, eq.HighMidGain} {
				record[key][parameter] = eqGainZero
			}
			for parameter := eq.GraphicLevel; parameter <= eq.Band16kHz; parameter++ {
				record[key][parameter] = eqGainZero
			}
		}

		record[ambience.Key][ambienceTimeOffset] = ambienceMinimumTicks
		file.UserPatch[i] = record
	}
	if populatedSlots {
		slot, err := ir.NewSlotFromCoefficients("Fixture IR", "fixture.wav", make([]byte, wav.CoefficientWordCount*wav.CoefficientWordBytes))
		if err != nil {
			return nil, err
		}
		for i := range file.ImpulseResponseData {
			file.ImpulseResponseData[i] = slot
		}
	}
	return file, nil
}
