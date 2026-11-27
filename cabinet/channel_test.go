package cabinet_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/cabinet"
)

func TestSelectionEncoding(t *testing.T) {
	for _, tc := range []struct {
		position      cabinet.Selection
		address, name string
	}{
		{0, "00 00 00", "THRU"},
		{9, "00 00 09", "112 NATURAL D57+R121-S"},
		{37, "00 02 05", "212 JC-120 DYN57-S"},
		{144, "00 09 00", "B810 A 81 CND87-L"},
		{145, "00 09 01", "112 CEL-CREM R121 DARK"},
		{155, "00 09 0B", "412 CEL-V30 MULTI+ROOM R"},
		{156, "00 09 0C", "Reserved cabinet 156"},
		{208, "00 0D 00", "Reserved cabinet 208"},
		{209, "00 0D 01", "USER IR 1"},
		{255, "00 0F 0F", "USER IR 47"},
		{256, "01 00 00", "USER IR 48"},
		{335, "01 04 0F", "USER IR 127"},
		{336, "01 05 00", "USER IR 128"},
	} {
		var block cabinet.Block
		if err := block.SetSelection(cabinet.A, tc.position); err != nil {
			t.Fatal(err)
		}
		record := map[string][]string{cabinet.KeyA: make([]string, cabinet.ChannelSize), cabinet.KeyB: make([]string, cabinet.ChannelSize)}
		if err := block.EncodeChannelsInto(record); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(record[cabinet.KeyA], " "); got != "00 "+tc.address+" 00 00" {
			t.Fatal(got)
		}
		var decoded cabinet.Block
		if err := decoded.DecodeChannels(record); err != nil {
			t.Fatal(err)
		}
		if got, err := decoded.Selection(cabinet.A); err != nil || got != tc.position || got.String() != tc.name {
			t.Fatal(tc, got, err)
		}
	}
	for slot := 1; slot <= 128; slot++ {
		got, err := cabinet.UserImpulseResponse(slot)
		if err != nil || int(got) != 208+slot {
			t.Fatal(slot, got, err)
		}
	}
	for _, slot := range []int{0, 129} {
		if _, err := cabinet.UserImpulseResponse(slot); err == nil {
			t.Fatal(slot)
		}
	}
}

func TestChannelEditsPreserveUnknownData(t *testing.T) {
	var block cabinet.Block
	record := map[string][]string{
		cabinet.KeyA: strings.Fields("ab 00 0a 00 ff 00 a-extension"),
		cabinet.KeyB: strings.Fields("cd 01 10 00 64 fe b-extension"),
	}
	if err := block.DecodeChannels(record); err != nil {
		t.Fatal(err)
	}
	if _, err := block.Selection(cabinet.A); err == nil {
		t.Fatal("accepted invalid high nibble")
	}
	if _, err := block.Selection(cabinet.B); err == nil {
		t.Fatal("accepted invalid bank nibble")
	}
	if _, err := block.MicLevel(cabinet.A); err == nil {
		t.Fatal("accepted unknown mic level")
	}
	if _, err := block.DirectMix(cabinet.B); err == nil {
		t.Fatal("accepted unknown direct mix")
	}
	before := block
	for _, v := range []int{cabinet.MinLevel - 1, cabinet.MaxLevel + 1, 256} {
		if err := block.SetMicLevel(cabinet.A, v); err == nil {
			t.Fatal(v)
		}
		if err := block.SetDirectMix(cabinet.B, v); err == nil {
			t.Fatal(v)
		}
	}
	for _, p := range []cabinet.Selection{337, 65535} {
		if err := block.SetSelection(cabinet.A, p); err == nil {
			t.Fatal(p)
		}
	}
	if before != block {
		t.Fatal("rejected edit changed cabinet data")
	}
	block.SetLinked(true)
	if err := block.SetMicLevel(cabinet.A, cabinet.MaxLevel); err != nil {
		t.Fatal(err)
	}
	if err := block.SetDirectMix(cabinet.B, cabinet.MinLevel); err != nil {
		t.Fatal(err)
	}
	if err := block.EncodeChannelsInto(record); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(record[cabinet.KeyA], strings.Fields("ab 00 0a 00 64 00 a-extension")) || !slices.Equal(record[cabinet.KeyB], strings.Fields("cd 01 10 00 64 00 b-extension")) {
		t.Fatal(record)
	}
}

func TestReservedCabinetPositionsWhileLinked(t *testing.T) {
	var block cabinet.Block
	block.SetLinked(true)
	for position := cabinet.LastFactory + 1; position < cabinet.FirstUserImpulseResponse; position++ {
		if err := block.SetSelection(cabinet.B, position); err != nil {
			t.Fatal(err)
		}
		if got, err := block.Selection(cabinet.B); got != position || err != nil {
			t.Fatal(position, got, err)
		}
		if got, err := block.Selection(cabinet.A); got != cabinet.Thru || err != nil {
			t.Fatal(position, got, err)
		}
	}
}
