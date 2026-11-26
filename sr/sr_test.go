package sr_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/sr"
)

func fixture(t *testing.T) (*sr.Editor, []string) {
	t.Helper()
	block := strings.Fields("00 00 06 04 06 04 00 00 fa")
	editor, err := sr.OpenPatch(map[string][]string{"PATCH%SR": block})
	if err != nil {
		t.Fatal(err)
	}
	return editor, block
}

func TestLevelEncoding(t *testing.T) {
	for _, field := range []struct {
		p      sr.Parameter
		offset int
	}{{sr.SendLevel, 2}, {sr.ReturnLevel, 4}} {
		e, block := fixture(t)
		for _, c := range []struct {
			value     int
			high, low string
		}{
			{0, "00", "00"}, {15, "00", "0F"}, {16, "01", "00"}, {50, "03", "02"},
			{100, "06", "04"}, {127, "07", "0F"}, {128, "08", "00"}, {200, "0C", "08"},
		} {
			want := slices.Clone(block)
			want[field.offset], want[field.offset+1] = c.high, c.low
			if err := e.Set(field.p, c.value); err != nil {
				t.Fatal(err)
			}
			if got, err := e.Value(field.p); err != nil || got != c.value || !slices.Equal(block, want) {
				t.Fatalf("offset %d: want %d (%s %s), got %d, %v, %v", field.offset, c.value, c.high, c.low, got, err, block)
			}
		}
	}
}

func TestInvalidData(t *testing.T) {
	e, block := fixture(t)
	for _, c := range []struct {
		offset int
		token  string
	}{{2, "1F"}, {3, "10"}, {2, "XY"}, {3, "4"}, {2, "0D"}} {
		old := block[c.offset]
		block[c.offset] = c.token
		if _, err := e.Value(sr.SendLevel); err == nil {
			t.Errorf("accepted %s at %d", c.token, c.offset)
		}
		block[c.offset] = old
	}
	for _, p := range []sr.Parameter{sr.Switch, sr.LoopMode, sr.SendLevel, sr.ReturnLevel, sr.Adjust, sr.LoopPosition, 3, 5, 255} {
		max := map[sr.Parameter]int{sr.Switch: 1, sr.LoopMode: 3, sr.SendLevel: 200, sr.ReturnLevel: 200, sr.Adjust: 100, sr.LoopPosition: 1}
		before := slices.Clone(block)
		for _, v := range []int{-1, max[p] + 1} {
			if err := e.Set(p, v); err == nil || !slices.Equal(block, before) {
				t.Fatalf("invalid write offset %d value %d", p, v)
			}
		}
	}
	for _, short := range [][]string{nil, block[:7]} {
		if _, err := sr.OpenPatch(map[string][]string{sr.PatchKey: short}); err == nil {
			t.Fatal("opened incomplete block")
		}
	}
}

func TestSwitchAndAdjust(t *testing.T) {
	e, block := fixture(t)
	block[1] = "FE"
	if _, err := e.Mode(); err == nil {
		t.Fatal("accepted unknown mode")
	}
	for _, on := range []bool{true, false} {
		if err := e.SetEnabled(on); err != nil {
			t.Fatal(err)
		}
		if got, err := e.Enabled(); err != nil || got != on {
			t.Fatal(got, err)
		}
	}
	if err := e.Set(sr.Adjust, 100); err != nil {
		t.Fatal(err)
	}
	if got, err := e.Value(sr.Adjust); err != nil || got != 100 {
		t.Fatal(got, err)
	}
	if want := strings.Fields("00 FE 06 04 06 04 64 00 fa"); !slices.Equal(block, want) {
		t.Fatal(block)
	}
}
