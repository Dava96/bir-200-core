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
		UserPatch:           fixtureMemories(),
		ImpulseResponseData: make([]ir.Slot, ir.SlotCount),
	}
	if populatedSlots {
		if err := populateFixtureIRSlots(file.ImpulseResponseData); err != nil {
			return nil, err
		}
	}
	return file, nil
}

func fixtureMemories() []bank.EncodedBlocks {
	memories := make([]bank.EncodedBlocks, system.MaxMemory)
	for index := range memories {
		memories[index] = fixturePatch(index + 1)
	}
	return memories
}

func fixturePatch(memory int) bank.EncodedBlocks {
	record := zeroFixturePatchBlocks()
	record[bank.NameKey] = fixturePatchName(memory)
	record[bank.InputKey] = []string{"01"}
	record[eq.PatchKey] = []string{"00"}
	record["PATCH%ROUNDTRIP_SENTINEL"] = []string{"5A"}
	for _, key := range []string{eq.PatchKeyA, eq.PatchKeyB} {
		setFixtureEQToFlat(record[key])
	}
	record[ambience.Key][ambienceTimeOffset] = ambienceMinimumTicks
	return record
}

func zeroFixturePatchBlocks() bank.EncodedBlocks {
	widths := map[string]int{
		amp.Key: amp.BlockSize, cabinet.Key: cabinet.BlockSize,
		cabinet.KeyA: cabinet.ChannelSize, cabinet.KeyB: cabinet.ChannelSize,
		eq.PatchKeyA: eq.ChannelSize, eq.PatchKeyB: eq.ChannelSize,
		expression.Key: expression.BlockSize, ambience.Key: ambience.BlockSize,
		noisesuppressor.Key: noisesuppressor.BlockSize, sendreturn.Key: sendreturn.BlockSize,
		onboardfootswitch.DownKey: assignment.BlockSize, onboardfootswitch.UpKey: assignment.BlockSize,
		externalctl.CTL1Key: assignment.BlockSize, externalctl.CTL2Key: assignment.BlockSize,
	}
	record := make(bank.EncodedBlocks, len(widths))
	for key, width := range widths {
		record[key] = strings.Fields(strings.Repeat("00 ", width))
	}
	return record
}

func fixturePatchName(memory int) []string {
	name := fmt.Sprintf("%-*s", bank.NameSize, fmt.Sprintf("Test %03d", memory))
	encoded := make([]string, bank.NameSize)
	for offset, b := range []byte(name) {
		encoded[offset] = fmt.Sprintf("%02X", b)
	}
	return encoded
}

func setFixtureEQToFlat(block []string) {
	for _, parameter := range []eq.Parameter{eq.LowGain, eq.HighGain, eq.ParametricLevel, eq.LowMidGain, eq.HighMidGain} {
		block[parameter] = eqGainZero
	}
	for parameter := eq.GraphicLevel; parameter <= eq.Band16kHz; parameter++ {
		block[parameter] = eqGainZero
	}
}

func populateFixtureIRSlots(slots []ir.Slot) error {
	slot, err := ir.NewSlotFromCoefficients("Fixture IR", "fixture.wav", make([]byte, wav.CoefficientWordCount*wav.CoefficientWordBytes))
	if err != nil {
		return err
	}
	for i := range slots {
		slots[i] = slot
	}
	return nil
}
