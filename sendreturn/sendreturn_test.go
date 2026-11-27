package sendreturn_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/sendreturn"
)

func fixture(t *testing.T) (sendreturn.Block, []string) {
	t.Helper()
	hexStrings := strings.Fields("00 00 06 04 06 04 00 00 fa")
	block, err := sendreturn.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	return block, hexStrings
}

func TestLevelEncoding(t *testing.T) {
	for _, field := range []struct {
		p      sendreturn.Parameter
		offset int
	}{{sendreturn.SendLevel, 2}, {sendreturn.ReturnLevel, 4}} {
		block, hexStrings := fixture(t)
		for _, c := range []struct {
			value     int
			high, low string
		}{
			{0, "00", "00"}, {15, "00", "0F"}, {16, "01", "00"}, {50, "03", "02"},
			{100, "06", "04"}, {127, "07", "0F"}, {128, "08", "00"}, {200, "0C", "08"},
		} {
			want := slices.Clone(hexStrings)
			want[field.offset], want[field.offset+1] = c.high, c.low
			if err := block.Set(field.p, c.value); err != nil {
				t.Fatal(err)
			}
			if err := block.EncodeInto(hexStrings); err != nil {
				t.Fatal(err)
			}
			if got, err := block.Value(field.p); err != nil || got != c.value || !slices.Equal(hexStrings, want) {
				t.Fatalf("offset %d: want %d (%s %s), got %d, %v, %v", field.offset, c.value, c.high, c.low, got, err, hexStrings)
			}
		}
	}
}

func TestInvalidData(t *testing.T) {
	block, hexStrings := fixture(t)
	for _, c := range []struct {
		offset    int
		hexString string
	}{{2, "1F"}, {3, "10"}, {2, "XY"}, {3, "4"}, {2, "0D"}} {
		old := hexStrings[c.offset]
		hexStrings[c.offset] = c.hexString
		candidate, err := sendreturn.Decode(hexStrings)
		if err == nil {
			_, err = candidate.Value(sendreturn.SendLevel)
		}
		if err == nil {
			t.Errorf("accepted %s at %d", c.hexString, c.offset)
		}
		hexStrings[c.offset] = old
	}
	for _, p := range []sendreturn.Parameter{sendreturn.Switch, sendreturn.LoopMode, sendreturn.SendLevel, sendreturn.ReturnLevel, sendreturn.Adjust, sendreturn.LoopPosition, 3, 5, 255} {
		max := map[sendreturn.Parameter]int{sendreturn.Switch: 1, sendreturn.LoopMode: 3, sendreturn.SendLevel: 200, sendreturn.ReturnLevel: 200, sendreturn.Adjust: 100, sendreturn.LoopPosition: 1}
		before := block
		for _, v := range []int{-1, max[p] + 1} {
			if err := block.Set(p, v); err == nil || block != before {
				t.Fatalf("invalid write offset %d value %d", p, v)
			}
		}
	}
	for _, short := range [][]string{nil, hexStrings[:7]} {
		if _, err := sendreturn.Decode(short); err == nil {
			t.Fatal("opened incomplete block")
		}
	}
}

func TestSwitchAndAdjust(t *testing.T) {
	_, hexStrings := fixture(t)
	hexStrings[1] = "FE"
	block, err := sendreturn.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := block.SignalMode(); err == nil {
		t.Fatal("accepted unknown mode")
	}
	for _, on := range []bool{true, false} {
		if err := block.SetEnabled(on); err != nil {
			t.Fatal(err)
		}
		if got, err := block.Enabled(); err != nil || got != on {
			t.Fatal(got, err)
		}
	}
	if err := block.Set(sendreturn.Adjust, 100); err != nil {
		t.Fatal(err)
	}
	if got, err := block.Value(sendreturn.Adjust); err != nil || got != 100 {
		t.Fatal(got, err)
	}
	if err := block.EncodeInto(hexStrings); err != nil {
		t.Fatal(err)
	}
	if want := strings.Fields("00 FE 06 04 06 04 64 00 fa"); !slices.Equal(hexStrings, want) {
		t.Fatal(hexStrings)
	}
}
