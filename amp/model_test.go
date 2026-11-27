package amp_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/amp"
)

func TestModel(t *testing.T) {
	block, hexStrings := fixture(t)
	if err := block.SetModel(amp.DiamondAmp); err != nil {
		t.Fatal(err)
	}
	if err := block.EncodeInto(hexStrings); err != nil {
		t.Fatal(err)
	}
	if model, err := block.Model(); err != nil || model != amp.DiamondAmp || hexStrings[0] != "04" {
		t.Fatal(model, err, hexStrings)
	}
}

func TestUnknownModel(t *testing.T) {
	_, hexStrings := fixture(t)
	hexStrings[amp.ModelType] = "FE"
	block, err := amp.Decode(hexStrings)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := block.Model(); err == nil {
		t.Fatal("accepted unknown model")
	}
}
