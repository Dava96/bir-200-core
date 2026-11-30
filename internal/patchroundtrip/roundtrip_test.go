package patchroundtrip

import (
	"encoding/json"

	"reflect"
	"strings"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/system"
)

func requireFixture(t *testing.T, irs bool) *backup.File {
	t.Helper()
	file, err := Fixture(irs)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func requirePlan(t *testing.T, file *backup.File, domain, profile string) Plan {
	t.Helper()
	plan, err := NewPlan(file, domain, profile)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func reopen(t *testing.T, file *backup.File) *backup.File {
	t.Helper()
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := backup.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func editedBank(t *testing.T, original *backup.File, domain string, candidate Bank) *backup.File {
	t.Helper()
	file := reopen(t, original)
	controls, err := controlsFor(domain, original)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range candidate.Rows {
		applyPatchRow(t, file, controls, row)
	}
	return reopen(t, file)
}

func applyPatchRow(t *testing.T, file *backup.File, controls []control, row Row) {
	t.Helper()
	p, err := file.Patch(row.Memory)
	if err != nil {
		t.Fatal(err)
	}
	applyPatchControls(t, p, controls, row)
	if err := file.SetPatch(row.Memory, p); err != nil {
		t.Fatal(err)
	}
}

func applyPatchControls(t *testing.T, patch *bank.Patch, controls []control, row Row) {
	t.Helper()
	for _, c := range controls {
		if v, ok := row.Values[c.id]; ok {
			if err := c.set(patch, v); err != nil {
				t.Fatalf("memory %03d control %s=%g: %v", row.Memory, c.id, v, err)
			}
		}
	}
}

func TestFullDomains(t *testing.T) {
	for _, domain := range Domains() {
		t.Run(domain, func(t *testing.T) {
			assertFullDomainRoundTrip(t, domain)
		})
	}
}

func assertFullDomainRoundTrip(t *testing.T, domain string) {
	t.Helper()
	original := requireFixture(t, domain == "cabinet")
	plan := requirePlan(t, original, domain, Full)
	if !reflect.DeepEqual(plan, requirePlan(t, original, domain, Full)) {
		t.Fatal("matrix changed between builds")
	}
	assertSelectedMemoryExcluded(t, plan.Banks, 1)
	coverage := verifiedBankCoverage(t, original, plan)
	controls, err := controlsFor(domain, original)
	if err != nil {
		t.Fatal(err)
	}
	assertFullControlCoverage(t, controls, coverage)
}

func verifiedBankCoverage(t *testing.T, original *backup.File, plan Plan) map[string]map[float64]bool {
	t.Helper()
	coverage := make(map[string]map[float64]bool)
	for _, candidate := range plan.Banks {
		if err := Verify(original, editedBank(t, original, plan.Domain, candidate), plan.Domain, candidate); err != nil {
			t.Fatal(err)
		}
		recordBankCoverage(coverage, candidate.Rows)
	}
	return coverage
}

func recordBankCoverage(coverage map[string]map[float64]bool, rows []Row) {
	for _, row := range rows {
		recordRowCoverage(coverage, row.Values)
	}
}

func recordRowCoverage(coverage map[string]map[float64]bool, values map[string]float64) {
	for id, value := range values {
		if coverage[id] == nil {
			coverage[id] = make(map[float64]bool)
		}
		coverage[id][value] = true
	}
}

func assertFullControlCoverage(t *testing.T, controls []control, coverage map[string]map[float64]bool) {
	t.Helper()
	for _, c := range controls {
		assertControlValuesCovered(t, c, coverage[c.id])
	}
}

func assertControlValuesCovered(t *testing.T, c control, covered map[float64]bool) {
	t.Helper()
	for _, value := range c.values {
		if !covered[value] {
			t.Errorf("matrix missed %s=%g", c.id, value)
		}
	}
}

func TestVerifyReportsUnexpectedChanges(t *testing.T) {
	original := requireFixture(t, false)
	sample := requirePlan(t, original, "amp", Smoke).Banks[0]
	t.Run("stored byte", func(t *testing.T) {
		candidate := editedBank(t, original, "amp", sample)
		model := &candidate.UserPatch[0]["PATCH%AMP"][0]
		if *model == "01" {
			*model = "00"
		} else {
			*model = "01"
		}
		if err := Verify(original, candidate, "amp", sample); err == nil || !strings.Contains(err.Error(), "memory 001 PATCH%AMP[0]") {
			t.Fatalf("unexpected result: %v", err)
		}
	})
	t.Run("non patch section", func(t *testing.T) {
		candidate := editedBank(t, original, "amp", sample)
		candidate.System["SETUP%COM"][1] = "01"
		if err := Verify(original, candidate, "amp", sample); err == nil || !strings.Contains(err.Error(), "ALB section") {
			t.Fatalf("unexpected result: %v", err)
		}
	})
}

func TestPatchEditPreservesUnknownBlock(t *testing.T) {
	original := requireFixture(t, false)
	bank := requirePlan(t, original, "amp", Smoke).Banks[0]
	record := original.UserPatch[bank.Rows[0].Memory-1]
	const unknown = "PATCH%ROUNDTRIP_SENTINEL"
	record[unknown] = []string{"5A"}
	edited := editedBank(t, original, "amp", bank)
	if err := Verify(original, edited, "amp", bank); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownNullSectionCannotBeReplaced(t *testing.T) {
	file := requireFixture(t, false)
	data, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(data, &sections); err != nil {
		t.Fatal(err)
	}
	modified := func(key string) *backup.File {
		t.Helper()
		sections[key] = json.RawMessage("null")
		data, err := json.Marshal(sections)
		delete(sections, key)
		if err != nil {
			t.Fatal(err)
		}
		result, err := backup.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if err := Compare(modified("old"), modified("new")); err == nil || !strings.Contains(err.Error(), "old") {
		t.Fatalf("unexpected result: %v", err)
	}
}

func TestDevicePlanSkipsSelectedMemoryAndEmptySlots(t *testing.T) {
	file := requireFixture(t, true)
	const selected = 64
	if err := file.System.Set(system.SelectedMemory, selected); err != nil {
		t.Fatal(err)
	}
	clear(file.ImpulseResponseData[:len(file.ImpulseResponseData)-1])
	plan := requirePlan(t, file, "cabinet", Full)
	const builtInCount = 156
	if len(plan.CabinetChoices) != builtInCount+1 || plan.CabinetChoices[builtInCount] != float64(cabinet.LastUserImpulseResponse) {
		t.Fatal("cabinet choices do not reflect the populated slot")
	}
	assertSelectedMemoryExcluded(t, plan.Banks, selected)
}

func assertSelectedMemoryExcluded(t *testing.T, banks []Bank, selected int) {
	t.Helper()
	for _, candidate := range banks {
		assertBankLeavesSelectedMemoryUntouched(t, candidate.Rows, selected)
	}
}

func assertBankLeavesSelectedMemoryUntouched(t *testing.T, rows []Row, selected int) {
	t.Helper()
	for _, row := range rows {
		if row.Memory == selected {
			t.Fatal("matrix contains the active memory")
		}
	}
}
