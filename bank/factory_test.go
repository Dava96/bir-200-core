package bank_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
)

func TestFactoryPatchesMatchFreshBackup(t *testing.T) {
	data, err := os.ReadFile("../internal/patchroundtrip/testdata/FRESH.alb")
	if err != nil {
		t.Fatal(err)
	}
	file, err := backup.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(file.UserPatch) != assignment.MemoryCount {
		t.Fatalf("fixture contains %d memories", len(file.UserPatch))
	}
	for index, want := range file.UserPatch {
		memory := index + 1
		patch, err := bank.FactoryPatch(memory)
		if err != nil {
			t.Fatal(err)
		}
		record, err := patch.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(record, want) {
			t.Fatalf("factory memory %d differs from the backup", memory)
		}
	}
	for _, memory := range []int{0, assignment.MemoryCount + 1} {
		if _, err := bank.FactoryPatch(memory); err == nil {
			t.Errorf("factory memory %d should be out of range", memory)
		}
	}
}
