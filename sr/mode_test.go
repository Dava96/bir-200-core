package sr_test

import (
	"github.com/Dava96/bir-200-core/sr"
	"testing"
)

func TestMode(t *testing.T) {
	e, block := fixture(t)
	for _, c := range []struct {
		mode  sr.Mode
		token string
	}{{sr.NormalMono, "00"}, {sr.NormalStereo, "01"}, {sr.DirectMixMono, "02"}, {sr.DirectMixStereo, "03"}} {
		if err := e.SetMode(c.mode); err != nil {
			t.Fatal(err)
		}
		if got, err := e.Mode(); err != nil || got != c.mode || block[1] != c.token {
			t.Fatal(got, err, block)
		}
	}
}
