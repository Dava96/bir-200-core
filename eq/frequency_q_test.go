package eq_test

import (
	"github.com/Dava96/bir-200-core/eq"
	"testing"
)

func TestMidBandValues(t *testing.T) {
	_, editor := openFixture(t, eq.PatchKey)
	for _, band := range []eq.MidBand{eq.LowMid, eq.HighMid} {
		for _, hz := range eq.Frequencies() {
			if err := editor.SetFrequency(eq.B, band, hz); err != nil {
				t.Fatal(err)
			}
			if got, err := editor.Frequency(eq.B, band); err != nil || got != hz {
				t.Fatalf("frequency: got %v, %v; want %v", got, err, hz)
			}
		}
		for _, q := range eq.QFactors() {
			if err := editor.SetQFactor(eq.B, band, q); err != nil {
				t.Fatal(err)
			}
			if got, err := editor.QFactor(eq.B, band); err != nil || got != q {
				t.Fatalf("Q: got %v, %v; want %v", got, err, q)
			}
		}
	}
	if err := editor.SetFrequency(eq.A, eq.MidBand(2), eq.Freq500Hz); err == nil {
		t.Fatal("accepted unknown mid band")
	}
}
