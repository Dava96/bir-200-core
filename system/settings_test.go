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
		if tc.field == MemoryRangeMin {
			dst[1] = "7F"
		}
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

func TestInputLevelSlots(t *testing.T) {
	block := strings.Fields("09 14 14 14 14 14 14 14 14 14 14")
	s := Settings{"SYSTEM%INPUT": block}
	for slot := 1; slot <= 10; slot++ {
		for _, tc := range []struct {
			dB  int
			raw string
		}{{-20, "00"}, {0, "14"}, {20, "28"}} {
			want := slices.Clone(block)
			want[slot] = tc.raw
			if err := s.SetInputLevel(slot, tc.dB); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(block, want) {
				t.Fatalf("slot %d: got %v, want %v", slot, block, want)
			}
			got, err := s.InputLevel(slot)
			if err != nil || int(got) != tc.dB {
				t.Fatalf("slot %d: got %d dB, %v", slot, got, err)
			}
		}
	}
	before := slices.Clone(block)
	for _, slot := range []int{MinInputSetting - 1, MaxInputSetting + 1} {
		if _, err := s.InputLevel(slot); err == nil {
			t.Errorf("read invalid slot %d", slot)
		}
		if err := s.SetInputLevel(slot, 0); err == nil {
			t.Errorf("wrote invalid slot %d", slot)
		}
	}
	for _, dB := range []int{MinInputGain - 1, MaxInputGain + 1} {
		if err := s.SetInputLevel(MinInputSetting, dB); err == nil {
			t.Errorf("accepted %d dB", dB)
		}
	}
	if !slices.Equal(before, block) {
		t.Fatal("invalid write changed input block")
	}
	block[1] = "29"
	if _, err := s.InputLevel(1); err == nil {
		t.Fatal("accepted encoded gain above +20 dB")
	}
}

func TestMemoryRange(t *testing.T) {
	const (
		key       = "SYSTEM%MEMEXT"
		first     = 4
		last      = 8
		later     = 12
		lastLater = 16
		trailing  = "aa"
	)
	for _, tc := range []struct {
		name   string
		fields []string
		edit   func(Settings) error
		want   []string
	}{
		{"reversed pair", []string{"03", "07", trailing}, func(s Settings) error { return s.SetMemoryRange(last, first) }, nil},
		{"minimum above stored maximum", []string{"03", "07", trailing}, func(s Settings) error { return s.Set(MemoryRangeMin, later) }, nil},
		{"maximum below stored minimum", []string{"03", "07", trailing}, func(s Settings) error { return s.Set(MemoryRangeMax, 1) }, nil},
		{"minimum below bounds", []string{"03", "07", trailing}, func(s Settings) error { return s.SetMemoryRange(0, last) }, nil},
		{"maximum above bounds", []string{"03", "07", trailing}, func(s Settings) error { return s.SetMemoryRange(first, MaxMemory+1) }, nil},
		{"missing block", nil, func(s Settings) error { return s.SetMemoryRange(first, last) }, nil},
		{"short block", []string{"00"}, func(s Settings) error { return s.SetMemoryRange(first, last) }, nil},
		{"move both endpoints past old maximum", []string{"03", "07", trailing}, func(s Settings) error { return s.SetMemoryRange(later, lastLater) }, []string{"0B", "0F", trailing}},
		{"one selectable memory", []string{"03", "07", trailing}, func(s Settings) error { return s.Set(MemoryRangeMin, last) }, []string{"07", "07", trailing}},
		{"repair reversed backup", []string{"07", "03", trailing}, func(s Settings) error { return s.SetMemoryRange(first, last) }, []string{"03", "07", trailing}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fields := slices.Clone(tc.fields)
			settings := Settings{key: fields}
			err := tc.edit(settings)
			if tc.want == nil {
				if err == nil || !slices.Equal(fields, tc.fields) {
					t.Fatalf("invalid edit changed the block to %v, error: %v", fields, err)
				}
				return
			}
			if err != nil || !slices.Equal(fields, tc.want) {
				t.Fatalf("got %v, want %v, error: %v", fields, tc.want, err)
			}
		})
	}
}

func TestSettingsClone(t *testing.T) {
	const (
		unknown = "UNKNOWN%BLOCK"
		empty   = "EMPTY%BLOCK"
		absent  = "ABSENT%BLOCK"
		phones  = "SYSTEM%PHONES"
	)
	var missing Settings
	if missing.Clone() != nil {
		t.Fatal("nil settings cloned as a non-nil map")
	}
	original := Settings{
		phones:  {"00"},
		unknown: {"aB", "cd"},
		empty:   {},
		absent:  nil,
	}
	cloned := original.Clone()
	if !slices.Equal(cloned[unknown], original[unknown]) || cloned[empty] == nil || cloned[absent] != nil {
		t.Fatalf("clone changed the stored blocks: %v", cloned)
	}
	if err := cloned.Set(PhonesVolume, MaxPhonesLevel); err != nil {
		t.Fatal(err)
	}
	cloned[unknown][0] = "12"
	delete(cloned, absent)
	if _, ok := original[absent]; !ok || original[unknown][0] != "aB" || original[phones][0] != "00" {
		t.Fatalf("editing the copy changed the original: %v", original)
	}
}

func TestOutputTypeIDs(t *testing.T) {
	settings := Settings{"SYSTEM%OUT_A": {"00"}, "SYSTEM%OUT_B": {"00"}}
	for id, outputType := range []int{
		OutputLine, OutputJC120Return, OutputJC120Input, OutputComboAmp1Return, OutputComboAmp1Input,
		OutputComboAmp2Return, OutputComboAmp2Input, OutputStackReturn, OutputStackInput,
		OutputBassAmpWithTweeter, OutputBassAmp,
	} {
		for _, parameter := range []Parameter{OutputAType, OutputBType} {
			if err := settings.Set(parameter, outputType); err != nil {
				t.Fatal(err)
			}
			field := parameters[parameter]
			raw, err := hexbyte.ReadValue(settings[field.key], 0, hexbyte.ByteWidth)
			if err != nil || raw != id {
				t.Fatalf("output type %d encoded as %d, want %d: %v", outputType, raw, id, err)
			}
		}
	}
}
