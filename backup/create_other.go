//go:build !windows

package backup

import "os"

func publishNewBackup(temp, path string) error {
	if err := os.Link(temp, path); err != nil {
		return err
	}
	_ = os.Remove(temp)
	return nil
}
