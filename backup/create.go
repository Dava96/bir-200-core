package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// CreateFile publishes a complete backup at a new path. It writes and syncs
// the backup beside the destination before publishing it. If the path already
// exists, CreateFile returns an error without changing the existing file.
func (f *File) CreateFile(path string) error {
	data, err := f.Encode()
	if err != nil {
		return fmt.Errorf("encode backup: %w", err)
	}
	const backupMode = 0600
	temp, err := writeTemp(filepath.Dir(path), ".bir-200-*.tmp", data, backupMode)
	if err != nil {
		return fmt.Errorf("write new backup: %w", err)
	}
	if err := publishNewBackup(temp, path); err != nil {
		return errors.Join(fmt.Errorf("publish new backup: %w", err), os.Remove(temp))
	}
	return nil
}
