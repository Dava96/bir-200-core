package patchroundtrip

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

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
		p, err := file.Patch(row.Memory)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range controls {
			if v, ok := row.Values[c.id]; ok {
				if err := c.set(p, v); err != nil {
					t.Fatalf("memory %03d control %s=%g: %v", row.Memory, c.id, v, err)
				}
			}
		}
		if err := file.SetPatch(row.Memory, p); err != nil {
			t.Fatal(err)
		}
	}
	return reopen(t, file)
}

func TestFullDomains(t *testing.T) {
	for _, domain := range Domains() {
		t.Run(domain, func(t *testing.T) {
			original := requireFixture(t, domain == "cabinet")
			plan := requirePlan(t, original, domain, Full)
			if !reflect.DeepEqual(plan, requirePlan(t, original, domain, Full)) {
				t.Fatal("matrix changed between builds")
			}
			coverage := make(map[string]map[float64]bool)
			for _, candidate := range plan.Banks {
				if err := Verify(original, editedBank(t, original, domain, candidate), domain, candidate); err != nil {
					t.Fatal(err)
				}
				for _, row := range candidate.Rows {
					if row.Memory == 1 {
						t.Fatal("matrix writes the selected memory")
					}
					for id, v := range row.Values {
						if coverage[id] == nil {
							coverage[id] = make(map[float64]bool)
						}
						coverage[id][v] = true
					}
				}
			}
			controls, err := controlsFor(domain, original)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range controls {
				for _, value := range c.values {
					if !coverage[c.id][value] {
						t.Errorf("matrix missed %s=%g", c.id, value)
					}
				}
			}
		})
	}
}

func TestVerifyReportsUnexpectedChanges(t *testing.T) {
	original := requireFixture(t, false)
	sample := requirePlan(t, original, "amp", Smoke).Banks[0]
	t.Run("stored byte", func(t *testing.T) {
		candidate := editedBank(t, original, "amp", sample)
		candidate.UserPatch[0]["PATCH%AMP"][0] = "01"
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
	for i := range file.ImpulseResponseData {
		if i != len(file.ImpulseResponseData)-1 {
			file.ImpulseResponseData[i] = nil
		}
	}
	plan := requirePlan(t, file, "cabinet", Full)
	const builtInCount = 156
	if len(plan.CabinetChoices) != builtInCount+1 || plan.CabinetChoices[builtInCount] != float64(cabinet.LastUserImpulseResponse) {
		t.Fatal("cabinet choices do not reflect the populated slot")
	}
	for _, bank := range plan.Banks {
		for _, row := range bank.Rows {
			if row.Memory == selected {
				t.Fatal("matrix contains the active memory")
			}
		}
	}
}

type fakeDevice struct {
	file         *backup.File
	t            *testing.T
	restoreCalls int
	failFirst    bool
	dirty        bool
}

func (d *fakeDevice) ReadBackup(context.Context) (*backup.File, error) {
	return reopen(d.t, d.file), nil
}
func (d *fakeDevice) ReadLive(context.Context) (int, *bank.Patch, error) {
	p, err := d.file.Patch(1)
	if err == nil && d.dirty {
		err = p.SetName("Unsaved")
	}
	return 1, p, err
}
func (d *fakeDevice) ReadMemory(_ context.Context, memory int) (*bank.Patch, error) {
	return d.file.Patch(memory)
}
func (d *fakeDevice) RestoreBackup(ctx context.Context, file *backup.File) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	d.restoreCalls++
	d.file = reopen(d.t, file)
	if d.failFirst && d.restoreCalls == 1 {
		return errors.New("simulated interrupted write")
	}
	return nil
}

func TestRestoreAfterSuccessAndInterruption(t *testing.T) {
	original := requireFixture(t, false)
	bank := requirePlan(t, original, "noise", Smoke).Banks[0]
	edited := editedBank(t, original, "noise", bank)
	for _, name := range []string{"success", "partial write", "unsaved edit"} {
		t.Run(name, func(t *testing.T) {
			device := &fakeDevice{file: original, t: t, failFirst: name == "partial write", dirty: name == "unsaved edit"}
			err := ExerciseDevice(t.Context(), device, original, []*backup.File{edited}, time.Second, func(string) {})
			if (err == nil) != (name == "success") {
				t.Fatalf("unexpected result: %v", err)
			}
			wantWrites := 2
			if device.dirty {
				wantWrites = 0
			}
			if device.restoreCalls != wantWrites {
				t.Errorf("got %d restore calls, want %d", device.restoreCalls, wantWrites)
			}
			if err := Compare(original, device.file); err != nil {
				t.Fatal(err)
			}
		})
	}
}
