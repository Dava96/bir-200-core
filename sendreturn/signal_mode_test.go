package sendreturn_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/sendreturn"
)

func TestMode(t *testing.T) {
	block, hexStrings := fixture(t)
	for _, c := range []struct {
		mode      sendreturn.SignalMode
		hexString string
	}{{sendreturn.NormalMono, "00"}, {sendreturn.NormalStereo, "01"}, {sendreturn.DirectMixMono, "02"}, {sendreturn.DirectMixStereo, "03"}} {
		if err := block.SetSignalMode(c.mode); err != nil {
			t.Fatal(err)
		}
		if err := block.EncodeInto(hexStrings); err != nil {
			t.Fatal(err)
		}
		if got, err := block.SignalMode(); err != nil || got != c.mode || hexStrings[1] != c.hexString {
			t.Fatal(got, err, hexStrings)
		}
	}
}
