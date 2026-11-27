package amp_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/amp"
)

func TestGainSetting(t *testing.T) {
	block, hexStrings := fixture(t)
	if err := block.SetGainSetting(amp.GainHigh); err != nil {
		t.Fatal(err)
	}
	if err := block.EncodeInto(hexStrings); err != nil {
		t.Fatal(err)
	}
	if setting, err := block.GainSetting(); err != nil || setting != amp.GainHigh || hexStrings[6] != "02" {
		t.Fatal(setting, err, hexStrings)
	}
}
