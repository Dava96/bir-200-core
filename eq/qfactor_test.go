package eq_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/eq"
)

func TestQFactorValues(t *testing.T) {
	_, block := decodeFixture(t, eq.PatchBlockKey)
	for _, band := range []eq.MidBand{eq.LowMid, eq.HighMid} {
		for _, q := range eq.QFactors() {
			if err := block.SetQFactor(eq.B, band, q); err != nil {
				t.Fatal(err)
			}
			if got, err := block.QFactor(eq.B, band); err != nil || got != q {
				t.Fatalf("Q: got %v, %v; want %v", got, err, q)
			}
		}
	}
}
