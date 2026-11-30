package patchroundtrip

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
)

func TestRejectsUnsupportedValues(t *testing.T) {
	for _, domain := range Domains() {
		t.Run(domain, func(t *testing.T) {
			assertDomainRejectsUnsupportedValues(t, domain)
		})
	}
}

func assertDomainRejectsUnsupportedValues(t *testing.T, domain string) {
	t.Helper()
	file := requireFixture(t, domain == "cabinet")
	controls, err := controlsFor(domain, file)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range controls {
		if c.id == "linked" {
			continue
		}
		t.Run(c.id, func(t *testing.T) {
			assertControlRejectsUnsupportedValues(t, file, c)
		})
	}
}

func assertControlRejectsUnsupportedValues(t *testing.T, file *backup.File, c control) {
	t.Helper()
	for _, value := range unsupportedValues(c) {
		t.Run(fmt.Sprintf("%g", value), func(t *testing.T) {
			assertRejectedWithoutPatchChange(t, file, c, value)
		})
	}
}

func unsupportedValues(c control) []float64 {
	minimum, maximum := c.values[0], c.values[len(c.values)-1]
	values := []float64{minimum - 1, maximum + 1}
	switch {
	case c.id == "timeMs":
		return append(values, minimum+ambienceStepMS/2)
	case strings.HasSuffix(c.id, "Frequency"), strings.HasSuffix(c.id, "Q"):
		return append(values, (c.values[0]+c.values[1])/2)
	default:
		return values
	}
}

func assertRejectedWithoutPatchChange(t *testing.T, file *backup.File, c control, value float64) {
	t.Helper()
	const memory = 1
	patch, err := file.Patch(memory)
	if err != nil {
		t.Fatal(err)
	}
	before := encodePatch(t, patch)
	if err := c.set(patch, value); err == nil {
		t.Fatalf("%s accepted unsupported value %g", c.id, value)
	}
	if after := encodePatch(t, patch); !reflect.DeepEqual(before, after) {
		t.Fatalf("%s changed encoded patch after rejecting %g", c.id, value)
	}
}

func encodePatch(t *testing.T, patch *bank.Patch) bank.EncodedBlocks {
	t.Helper()
	record, err := patch.Encode()
	if err != nil {
		t.Fatal(err)
	}
	return record
}
