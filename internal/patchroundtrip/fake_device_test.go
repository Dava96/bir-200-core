package patchroundtrip

import (
	"context"
	"errors"
	"testing"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
)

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
