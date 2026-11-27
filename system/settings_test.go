package system

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

func TestNumericBoundaries(t *testing.T) {
	cases := []struct {
		field                       Parameter
		key                         string
		offset, width, bias, lo, hi int
	}{
		{PhonesVolume, "SYSTEM%PHONES", 0, 1, 0, 0, 100},
		{PhonesAmbienceLevel, "SYSTEM%PHONES", 2, 1, 0, 0, 100},
		{OutputAType, "SYSTEM%OUT_A", 0, 1, 0, 0, 10},
		{OutputBType, "SYSTEM%OUT_B", 0, 1, 0, 0, 10},
		{MemoryRangeMin, "SYSTEM%MEMEXT", 0, 1, -1, 1, 128},
		{MemoryRangeMax, "SYSTEM%MEMEXT", 1, 1, -1, 1, 128},
		{USBMode, "SYSTEM%USB", 0, 1, -1, 1, 2},
		{VendorDryOutLevel, "SYSTEM%USB", 1, 2, 0, 0, 200},
		{VendorEffectsInLevel, "SYSTEM%USB", 3, 2, 0, 0, 200},
		{VendorEffectsOutLevel, "SYSTEM%USB", 5, 2, 0, 0, 200},
		{VendorMixInLevel, "SYSTEM%USB", 7, 2, 0, 0, 200},
		{GenericEffectsOutLevel, "SYSTEM%USB", 9, 2, 0, 0, 200},
		{GenericMixInLevel, "SYSTEM%USB", 11, 2, 0, 0, 200},
		{VendorLoopbackLevel, "SYSTEM%USB", 14, 2, 0, 0, 200},
		{GenericLoopbackLevel, "SYSTEM%USB", 17, 2, 0, 0, 200},
		{MIDIThru, "SYSTEM%MIDI", 0, 1, 0, 0, 3},
		{USBThru, "SYSTEM%MIDI", 1, 1, 0, 0, 3},
		{MIDIReceiveChannel, "SYSTEM%MIDI", 2, 1, -1, 1, 17},
		{MIDITransmitChannel, "SYSTEM%MIDI", 3, 1, -1, 1, 18},
		{CCMemoryDownIndex, "SYSTEM%MIDI", 8, 1, 0, 0, 63},
		{CCMemoryUpIndex, "SYSTEM%MIDI", 9, 1, 0, 0, 63},
		{CCAmpGainIndex, "SYSTEM%MIDI", 10, 1, 0, 0, 63},
		{CCAmpLevelIndex, "SYSTEM%MIDI", 11, 1, 0, 0, 63},
		{CCAmpSoloSwitchIndex, "SYSTEM%MIDI", 12, 1, 0, 0, 63},
		{CCAmpSoloLevelIndex, "SYSTEM%MIDI", 13, 1, 0, 0, 63},
		{CCExternalCTL1Index, "SYSTEM%MIDI", 14, 1, 0, 0, 63},
		{CCExternalCTL2Index, "SYSTEM%MIDI", 15, 1, 0, 0, 63},
		{CCExpressionIndex, "SYSTEM%MIDI", 16, 1, 0, 0, 63},
		{CCBypassIndex, "SYSTEM%MIDI", 17, 1, 0, 0, 63},
		{AutoOff, "SYSTEM%PREF", 0, 1, 0, 0, 2},
		{LCDContrast, "SYSTEM%PREF", 1, 1, -1, 1, 16},
		{DisplayMode, "SYSTEM%PREF", 2, 1, 0, 0, 1},
		{CabinetDisplay, "SYSTEM%PREF", 4, 1, 0, 0, 1},
		{PlayCursor, "SYSTEM%PREF", 5, 1, 0, 0, 1},
		{InputPreference, "SYSTEM%INPUT", 0, 1, 0, 0, 10},
		{InputSetting1, "SYSTEM%INPUT", 1, 1, 20, -20, 20},
		{InputSetting2, "SYSTEM%INPUT", 2, 1, 20, -20, 20},
		{InputSetting3, "SYSTEM%INPUT", 3, 1, 20, -20, 20},
		{InputSetting4, "SYSTEM%INPUT", 4, 1, 20, -20, 20},
		{InputSetting5, "SYSTEM%INPUT", 5, 1, 20, -20, 20},
		{InputSetting6, "SYSTEM%INPUT", 6, 1, 20, -20, 20},
		{InputSetting7, "SYSTEM%INPUT", 7, 1, 20, -20, 20},
		{InputSetting8, "SYSTEM%INPUT", 8, 1, 20, -20, 20},
		{InputSetting9, "SYSTEM%INPUT", 9, 1, 20, -20, 20},
		{InputSetting10, "SYSTEM%INPUT", 10, 1, 20, -20, 20},
		{DownPreference, "SYSTEM%CTRL_PREF", 0, 1, 0, 0, 1},
		{UpPreference, "SYSTEM%CTRL_PREF", 1, 1, 0, 0, 1},
		{CTL1Preference, "SYSTEM%CTRL_PREF", 2, 1, 0, 0, 1},
		{CTL2Preference, "SYSTEM%CTRL_PREF", 3, 1, 0, 0, 1},
		{ExpressionPreference, "SYSTEM%CTRL_PREF", 4, 1, 0, 0, 1},
		{SelectedMemory, "SETUP%COM", 0, 2, -1, 1, 128},
	}
	for _, tc := range cases {
		s := Settings{tc.key: strings.Fields(strings.Repeat("00 ", 32))}
		dst := s[tc.key]
		for _, v := range []int{tc.lo, tc.hi} {
			if err := s.Set(tc.field, v); err != nil {
				t.Fatal(err)
			}
			actual, err := s.Value(tc.field)
			if err != nil || actual != v {
				t.Fatalf("%s/%d value %d: %v", tc.key, tc.offset, actual, err)
			}
			raw, err := hexbyte.ReadValue(dst, tc.offset, tc.width)
			if err != nil || raw != v+tc.bias {
				t.Fatalf("%s[%d] expected %d, got %d", tc.key, tc.offset, v+tc.bias, raw)
			}
		}
		before := slices.Clone(dst)
		for _, v := range []int{tc.lo - 1, tc.hi + 1} {
			if s.Set(tc.field, v) == nil || !slices.Equal(before, dst) {
				t.Fatalf("%s[%d] accepted %d", tc.key, tc.offset, v)
			}
		}
		dst[tc.offset] = "FF"
		if _, err := s.Value(tc.field); err == nil {
			t.Errorf("%s[%d] accepted FF", tc.key, tc.offset)
		}
	}
}
func TestSwitchBoundaries(t *testing.T) {
	cases := []struct {
		field  Switch
		key    string
		offset int
	}{
		{AmpEnabled, "SYSTEM%MODULE", 0},
		{CabinetEnabled, "SYSTEM%MODULE", 1},
		{AmbienceEnabled, "SYSTEM%MODULE", 2},
		{PhonesSurround, "SYSTEM%PHONES", 1},
		{OutputsLinked, "SYSTEM%OUT", 0},
		{VendorLoopback, "SYSTEM%USB", 13},
		{GenericLoopback, "SYSTEM%USB", 16},
		{ReceiveProgramChange, "SYSTEM%MIDI", 4},
		{TransmitProgramChange, "SYSTEM%MIDI", 5},
		{ReceiveControlChange, "SYSTEM%MIDI", 6},
		{TransmitControlChange, "SYSTEM%MIDI", 7},
		{PanelLock, "SYSTEM%PREF", 3},
		{ExpressionHold, "SYSTEM%PREF", 6},
	}
	for _, tc := range cases {
		s := Settings{tc.key: strings.Fields(strings.Repeat("00 ", 32))}
		for _, v := range []bool{true, false} {
			if err := s.SetEnabled(tc.field, v); err != nil {
				t.Fatal(err)
			}
			got, err := s.Enabled(tc.field)
			if err != nil || got != v {
				t.Fatalf("%s/%d: %v %v", tc.key, tc.offset, got, err)
			}
			want := "00"
			if v {
				want = "01"
			}
			if s[tc.key][tc.offset] != want {
				t.Fatal(tc)
			}
		}
		s[tc.key][tc.offset] = "02"
		if _, err := s.Enabled(tc.field); err == nil {
			t.Fatal(tc)
		}
	}
}
