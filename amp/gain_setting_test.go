package amp_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/amp"
)

func TestGainSetting(t *testing.T) {
	e, block := fixture(t)
	if err := e.SetGainSetting(amp.GainHigh); err != nil {
		t.Fatal(err)
	}
	if setting, err := e.GainSetting(); err != nil || setting != amp.GainHigh || block[6] != "02" {
		t.Fatal(setting, err, block)
	}
}
