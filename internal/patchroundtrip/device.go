package patchroundtrip

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/Dava96/bir-200-core/backup"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/system"
)

type Device interface {
	ReadBackup(context.Context) (*backup.File, error)
	ReadLive(context.Context) (int, *bank.Patch, error)
	ReadMemory(context.Context, int) (*bank.Patch, error)
	RestoreBackup(context.Context, *backup.File) error
}

func CheckLive(ctx context.Context, device Device, source *backup.File) error {
	selected, err := source.System.Value(system.SelectedMemory)
	if err != nil {
		return err
	}
	memory, live, err := device.ReadLive(ctx)
	if err != nil {
		return err
	}
	if memory != selected {
		return fmt.Errorf("selected memory changed from %03d to %03d", selected, memory)
	}
	stored, err := device.ReadMemory(ctx, memory)
	if err != nil {
		return err
	}
	a, err := live.Encode()
	if err != nil {
		return err
	}
	b, err := stored.Encode()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(a, b) {
		return fmt.Errorf("temporary edit buffer differs from stored memory %03d", memory)
	}
	if !reflect.DeepEqual(b, source.UserPatch[memory-1]) {
		return fmt.Errorf("stored memory %03d differs from the backup", memory)
	}
	return nil
}

// ExerciseDevice runs verified banks against the pedal and restores the original.
// The caller must persist and verify original before calling.
func ExerciseDevice(ctx context.Context, device Device, original *backup.File, candidates []*backup.File, timeout time.Duration, progress func(string)) (result error) {
	if err := CheckLive(ctx, device, original); err != nil {
		return err
	}
	defer func() {
		progress("Restoring the original backup.")
		recovery, stop := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer stop()
		err := transfer(recovery, device, original)
		if err == nil {
			err = CheckLive(recovery, device, original)
		}
		if err != nil {
			result = errors.Join(result, fmt.Errorf("original restoration failed: %w", err))
			return
		}
		progress("Original backup and selected memory restored and independently verified.")
	}()
	for i, candidate := range candidates {
		progress(fmt.Sprintf("Loading bank %d of %d.", i+1, len(candidates)))
		err := func() error {
			bankCtx, stop := context.WithTimeout(ctx, timeout)
			defer stop()
			return transfer(bankCtx, device, candidate)
		}()
		if err != nil {
			return fmt.Errorf("bank %d: %w", i+1, err)
		}
		progress(fmt.Sprintf("Bank %d matched independent full readback.", i+1))
	}
	return nil
}

func transfer(ctx context.Context, device Device, expected *backup.File) error {
	if err := device.RestoreBackup(ctx, expected); err != nil {
		return err
	}
	readback, err := device.ReadBackup(ctx)
	if err != nil {
		return err
	}
	return Compare(expected, readback)
}
