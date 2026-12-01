package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFilePublishesWithoutReplacing(t *testing.T) {
	file, existing, original := replaceFixture(t)
	path := filepath.Join(filepath.Dir(existing), "export.alb")
	if err := file.CreateFile(path); err != nil {
		t.Fatal(err)
	}
	want, err := file.Encode()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("new backup differs from encoding: %v", err)
	}
	if err := file.CreateFile(existing); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected an existing-file error, got %v", err)
	}
	got, err = os.ReadFile(existing)
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("existing destination changed: %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 2 {
		t.Fatalf("unexpected directory entries after publishing: %v, %v", entries, err)
	}
}
