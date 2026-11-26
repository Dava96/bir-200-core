package sendreturn_test

import (
	"github.com/Dava96/bir-200-core/sendreturn"
	"testing"
)

func TestPosition(t *testing.T) {
	e, block := fixture(t)
	for _, c := range []struct {
		position  sendreturn.Position
		hexString string
	}{{sendreturn.PreCab, "00"}, {sendreturn.PostEQ, "01"}} {
		if err := e.SetPosition(c.position); err != nil {
			t.Fatal(err)
		}
		if got, err := e.Position(); err != nil || got != c.position || block[7] != c.hexString {
			t.Fatal(got, err, block)
		}
	}
}
