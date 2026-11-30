package patchroundtrip

import (
	"testing"
	"time"

	"github.com/Dava96/bir-200-core/backup"
)

func TestRestoreAfterSuccessAndInterruption(t *testing.T) {
	original := requireFixture(t, false)
	bank := requirePlan(t, original, "noise", Smoke).Banks[0]
	edited := editedBank(t, original, "noise", bank)
	for _, name := range []string{"success", "partial write", "unsaved edit"} {
		t.Run(name, func(t *testing.T) {
			assertDeviceRestoresOriginal(t, name, original, edited)
		})
	}
}

func assertDeviceRestoresOriginal(t *testing.T, name string, original, edited *backup.File) {
	t.Helper()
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
}
