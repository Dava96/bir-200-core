//go:build roundtrip_hardware && windows && cgo

package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"github.com/Dava96/bir-200-core/internal/patchroundtrip"
	"github.com/Dava96/bir-200-core/pedal"
	"gitlab.com/gomidi/midi/v2/drivers/rtmididrv"
)

const (
	deviceTimeout = 8 * time.Minute
	recoveryName  = "device-original.alb"
)

func withDevice(run func(context.Context, *pedal.Session) error) error {
	interrupt, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	driver, err := rtmididrv.New()
	if err != nil {
		return err
	}
	defer driver.Close()
	device, err := pedal.Connect(driver)
	if err != nil {
		return err
	}
	defer device.Close()
	return run(interrupt, device)
}

func capture(output string) error {
	return withDevice(func(ctx context.Context, device *pedal.Session) error {
		ctx, stop := context.WithTimeout(ctx, deviceTimeout)
		defer stop()
		file, err := device.ReadBackup(ctx)
		if err != nil {
			return err
		}
		if err := patchroundtrip.CheckLive(ctx, device, file); err != nil {
			return err
		}
		data, err := file.Encode()
		if err != nil {
			return err
		}
		return writeNew(output, data)
	})
}

func verifyPedal(directory string) error {
	baseline, candidates, err := verifyDirectory(directory)
	if err != nil {
		return err
	}
	return withDevice(func(ctx context.Context, device *pedal.Session) error {
		preflight, stop := context.WithTimeout(ctx, deviceTimeout)
		defer stop()
		original, err := device.ReadBackup(preflight)
		if err != nil {
			return err
		}
		if err := patchroundtrip.Compare(baseline, original); err != nil {
			return fmt.Errorf("device differs from captured baseline: %w", err)
		}
		data, err := original.Encode()
		if err != nil {
			return err
		}
		recovery := filepath.Join(directory, recoveryName)
		if err := writeNew(recovery, data); err != nil {
			return err
		}
		saved, err := readALB(recovery)
		if err != nil {
			return err
		}
		if err := patchroundtrip.Compare(original, saved); err != nil {
			return err
		}
		fmt.Printf("Verified recovery file: %s\n", recovery)
		return patchroundtrip.ExerciseDevice(ctx, device, saved, candidates, deviceTimeout, func(step string) {
			fmt.Println(step)
		})
	})
}
