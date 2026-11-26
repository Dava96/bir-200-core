package sr_test

import (
	"github.com/Dava96/bir-200-core/sr"
	"testing"
)

func TestPosition(t *testing.T) {
	e, block := fixture(t)
	for _, c := range []struct {
		position sr.Position
		token    string
	}{{sr.PreCab, "00"}, {sr.PostEQ, "01"}} {
		if err := e.SetPosition(c.position); err != nil {
			t.Fatal(err)
		}
		if got, err := e.Position(); err != nil || got != c.position || block[7] != c.token {
			t.Fatal(got, err, block)
		}
	}
}
