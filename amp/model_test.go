package amp_test

import (
	"testing"

	"github.com/Dava96/bir-200-core/amp"
)

func TestModel(t *testing.T) {
	e, block := fixture(t)
	if err := e.SetModel(amp.DiamondAmp); err != nil {
		t.Fatal(err)
	}
	if model, err := e.Model(); err != nil || model != amp.DiamondAmp || block[0] != "04" {
		t.Fatal(model, err, block)
	}
}

func TestUnknownModel(t *testing.T) {
	e, block := fixture(t)
	block[amp.ModelType] = "FE"
	if _, err := e.Model(); err == nil {
		t.Fatal("accepted unknown model")
	}
}
