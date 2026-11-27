package backup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func replaceFixture(t *testing.T) (*File, string, []byte) {
	t.Helper()
	original := []byte("{\n  \"device\": \"IR-200\", \"formatRev\": \"0000\", \"system\": {}, \"userPatch\": []\n}\n")
	file, err := Decode(original)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bank.alb")
	const testMode = 0640
	if err := os.WriteFile(path, original, testMode); err != nil {
		t.Fatal(err)
	}
	return file, path, original
}

func TestReplaceFileSavesRecoveryInTheRequestedDirectory(t *testing.T) {
	file, path, original := replaceFixture(t)
	dir := t.TempDir()
	result, err := file.ReplaceFile(path, original, &RecoveryCopy{Directory: dir, Pattern: "original-*.alb"})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(result.RecoveryPath) != dir {
		t.Fatalf("unexpected recovery path %q", result.RecoveryPath)
	}
	restore, err := os.ReadFile(result.RecoveryPath)
	if err != nil || !bytes.Equal(restore, original) {
		t.Fatalf("recovery does not match the original: %v", err)
	}
	readBack, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(readBack, result.Contents) || bytes.Equal(readBack, original) {
		t.Fatalf("unexpected saved contents: %v", err)
	}
	second, err := file.ReplaceFile(path, result.Contents, nil)
	if err != nil || second.RecoveryPath != "" {
		t.Fatalf("unexpected repeat save: %q, %v", second.RecoveryPath, err)
	}
}

func TestReplaceFileRejectsChangedDestination(t *testing.T) {
	file, path, original := replaceFixture(t)
	dir := t.TempDir()
	if _, err := file.ReplaceFile(path, original, nil); err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	result, err := file.ReplaceFile(path, original, &RecoveryCopy{Directory: dir, Pattern: "original-*.alb"})
	if !errors.Is(err, ErrBackupChanged) || result.RecoveryPath != "" || result.Contents != nil {
		t.Fatalf("unexpected stale save: %q, %v", result.RecoveryPath, err)
	}
	readBack, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(readBack, current) {
		t.Fatalf("stale save changed the destination: %v", err)
	}
}

func TestReplaceFileLeavesDestinationIntactWhenRecoveryFails(t *testing.T) {
	file, path, original := replaceFixture(t)
	recovery := &RecoveryCopy{Directory: filepath.Join(t.TempDir(), "missing"), Pattern: "original-*.alb"}
	result, err := file.ReplaceFile(path, original, recovery)
	if !errors.Is(err, os.ErrNotExist) || result.RecoveryPath != "" || result.Contents != nil {
		t.Fatalf("unexpected failed recovery: %q, %v", result.RecoveryPath, err)
	}
	readBack, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(readBack, original) {
		t.Fatalf("failed recovery changed the destination: %v", err)
	}
}

func TestReplaceFileRejectsSameSizeChange(t *testing.T) {
	file, path, original := replaceFixture(t)
	current := bytes.Replace(original, []byte("IR-200"), []byte("IR-201"), 1)
	const mode = 0600
	if err := os.WriteFile(path, current, mode); err != nil {
		t.Fatal(err)
	}
	if _, err := file.ReplaceFile(path, original, nil); !errors.Is(err, ErrBackupChanged) {
		t.Fatalf("unexpected same-size stale save: %v", err)
	}
	readBack, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(readBack, current) {
		t.Fatalf("stale save changed the destination: %v", err)
	}
}
