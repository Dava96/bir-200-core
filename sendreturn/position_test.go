package sendreturn_test

import (
	"github.com/Dava96/bir-200-core/sendreturn"
	"testing"
)

func TestPosition(t *testing.T) {
	block, hexStrings := fixture(t)
	for _, c := range []struct {
		position  sendreturn.Position
		hexString string
	}{{sendreturn.PreCab, "00"}, {sendreturn.PostEQ, "01"}} {
		if err := block.SetPosition(c.position); err != nil {
			t.Fatal(err)
		}
		if err := block.EncodeInto(hexStrings); err != nil {
			t.Fatal(err)
		}
		if got, err := block.Position(); err != nil || got != c.position || hexStrings[7] != c.hexString {
			t.Fatal(got, err, hexStrings)
		}
	}
}
