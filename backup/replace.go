package backup

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// ErrBackupChanged indicates that the destination no longer matches the backup
// the caller read. Reopen the backup before applying the edits again.
var ErrBackupChanged = errors.New("backup changed on disk")

// A RecoveryCopy specifies where to save the previous bytes of a backup.
// Directory must exist. Pattern is a file name pattern for [os.CreateTemp].
type RecoveryCopy struct {
	Directory string
	Pattern   string
}

// A ReplaceResult reports the written bytes and the path of any recovery copy.
// Contents is set on success and can be used as the next expected snapshot.
// RecoveryPath is set once the copy is complete, including when replacement
// subsequently fails.
type ReplaceResult struct {
	Contents     []byte
	RecoveryPath string
}

var replaceMu sync.Mutex

// ReplaceFile encodes the backup and replaces an existing regular file at path.
// Expected must be the exact bytes last read from or written to the destination.
// A mismatch returns [ErrBackupChanged]. Paths that end in a symbolic link
// must be resolved by the caller before replacement.
//
// With a non-nil recovery request, ReplaceFile writes the previous bytes to a
// new recovery file before replacing the destination. If the copy fails, the
// destination is left untouched. The replacement is written and synced to a
// temporary file beside the destination before it is renamed into place.
//
// Calls to ReplaceFile are serialized within a process. Coordinate with other
// writers if they may modify the destination during the final check and rename.
func (f *File) ReplaceFile(path string, expected []byte, recovery *RecoveryCopy) (ReplaceResult, error) {
	contents, err := f.Encode()
	if err != nil {
		return ReplaceResult{}, fmt.Errorf("encode backup: %w", err)
	}

	replaceMu.Lock()
	defer replaceMu.Unlock()

	mode, err := checkDestination(path, expected)
	if err != nil {
		return ReplaceResult{}, err
	}

	var result ReplaceResult
	dir := filepath.Dir(path)
	if recovery != nil {
		if recovery.Directory == "" {
			return result, errors.New("a recovery directory is required")
		}
		const recoveryMode = 0600
		result.RecoveryPath, err = writeTemp(recovery.Directory, recovery.Pattern, expected, recoveryMode)
		if err != nil {
			return result, fmt.Errorf("create recovery copy: %w", err)
		}
	}

	replacement, err := writeTemp(dir, ".bir-200-*.tmp", contents, mode)
	if err != nil {
		return result, fmt.Errorf("write replacement backup: %w", err)
	}
	if _, err = checkDestination(path, expected); err == nil {
		if err = os.Rename(replacement, path); err == nil {
			result.Contents = contents
			return result, nil
		}
		err = fmt.Errorf("replace backup: %w", err)
	}
	if cleanupErr := os.Remove(replacement); cleanupErr != nil {
		err = errors.Join(err, fmt.Errorf("remove temporary replacement: %w", cleanupErr))
	}
	return result, err
}

func checkDestination(path string, expected []byte) (os.FileMode, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, fmt.Errorf("inspect destination: %w", err)
	}
	if !info.Mode().IsRegular() {
		return 0, errors.New("the destination is no longer a regular file")
	}
	if info.Size() != int64(len(expected)) {
		return 0, ErrBackupChanged
	}
	if err := compareDestination(path, expected); err != nil {
		return 0, err
	}
	return info.Mode().Perm(), nil
}

func compareDestination(path string, expected []byte) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("read destination: %w", err)
	}
	defer func() { _ = file.Close() }()

	const compareChunkSize = 64 * 1024
	buf := make([]byte, min(len(expected), compareChunkSize))
	for len(expected) > 0 {
		chunk := buf[:min(len(buf), len(expected))]
		if _, err := io.ReadFull(file, chunk); err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return ErrBackupChanged
			}
			return fmt.Errorf("read destination: %w", err)
		}
		if !bytes.Equal(chunk, expected[:len(chunk)]) {
			return ErrBackupChanged
		}
		expected = expected[len(chunk):]
	}
	var trailing [1]byte
	if _, err := io.ReadFull(file, trailing[:]); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return fmt.Errorf("read destination: %w", err)
	}
	return ErrBackupChanged
}

func writeTemp(dir, pattern string, data []byte, mode os.FileMode) (path string, err error) {
	file, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			err = errors.Join(err, os.Remove(file.Name()))
			path = ""
		}
	}()
	if _, err := file.Write(data); err != nil {
		return "", err
	}
	if err := file.Chmod(mode); err != nil {
		return "", err
	}
	if err := file.Sync(); err != nil {
		return "", err
	}
	return file.Name(), nil
}
