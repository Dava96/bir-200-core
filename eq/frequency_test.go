package eq_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/eq"
)

func TestFrequencyValues(t *testing.T) {
	_, block := decodeFixture(t, eq.PatchBlockKey)
	for _, band := range []eq.MidBand{eq.LowMid, eq.HighMid} {
		for _, hz := range eq.Frequencies() {
			if err := block.SetFrequency(eq.B, band, hz); err != nil {
				t.Fatal(err)
			}
			if got, err := block.Frequency(eq.B, band); err != nil || got != hz {
				t.Fatalf("frequency: got %v, %v; want %v", got, err, hz)
			}
		}
	}
	if err := block.SetFrequency(eq.A, eq.MidBand(2), eq.Freq500Hz); err == nil {
		t.Fatal("accepted unknown mid band")
	}
}
