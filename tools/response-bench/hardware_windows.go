//go:build windows && amd64 && cgo && ir200bench

package main

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/pedal"
	"github.com/Dava96/bir-200-core/response"
	"github.com/Dava96/bir-200-core/response/wasapi"
	"gitlab.com/gomidi/midi/v2/drivers/rtmididrv"
)

const (
	measurementTimeout = 20 * time.Second
	restoreTimeout     = 10 * time.Second
	restoreAttempts    = 3
)

func measureHardware(ctx context.Context, output string) (result error) {
	driver, err := rtmididrv.New()
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, driver.Close()) }()
	session, err := pedal.Connect(driver)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, session.Close()) }()
	memory, original, err := session.ReadLive(ctx)
	if err != nil {
		return err
	}
	stored, err := session.ReadMemory(ctx, memory)
	if err != nil {
		return err
	}
	originalBlocks, err := original.Encode()
	if err != nil {
		return err
	}
	storedBlocks, err := stored.Encode()
	if err != nil {
		return err
	}
	dirty := false
	defer func() {
		if dirty {
			result = errors.Join(result, restorePatch(session, memory, original, originalBlocks, storedBlocks))
		}
	}()
	return runBench(output, func(s setting, stimulus response.Stimulus) (response.Result, error) {
		if err := ctx.Err(); err != nil {
			return response.Result{}, err
		}
		measureCtx, cancel := context.WithTimeout(ctx, measurementTimeout)
		defer cancel()
		dirty = true
		if err := session.EditLive(measureCtx, memory, s.apply); err != nil {
			return response.Result{}, err
		}
		selected, response, err := session.MeasureLive(measureCtx, wasapi.Transport{}, stimulus, response.Options{Repeat: true})
		if err != nil {
			return response, err
		}
		if selected != memory {
			return response, fmt.Errorf("expected memory %d, got %d", memory, selected)
		}
		return response, nil
	})
}

func restorePatch(session *pedal.Session, memory int, original *bank.Patch, originalBlocks, storedBlocks map[string][]string) error {
	var err error
	for range restoreAttempts {
		ctx, cancel := context.WithTimeout(context.Background(), restoreTimeout)
		err = session.EditLive(ctx, memory, func(p *bank.Patch) error {
			*p = *original
			return nil
		})
		cancel()
		if err == nil {
			break
		}
	}
	if err != nil {
		return fmt.Errorf("restore live patch: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), restoreTimeout)
	defer cancel()
	selected, live, err := session.ReadLive(ctx)
	if err != nil {
		return err
	}
	got, err := live.Encode()
	if err != nil {
		return err
	}
	if selected != memory || !reflect.DeepEqual(got, originalBlocks) {
		return errors.New("live restoration verification failed")
	}
	stored, err := session.ReadMemory(ctx, memory)
	if err != nil {
		return err
	}
	got, err = stored.Encode()
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(got, storedBlocks) {
		return errors.New("stored patch verification failed")
	}
	fmt.Printf("Restored and verified live and stored settings for memory %d\n", memory)
	return nil
}

func (s setting) apply(p *bank.Patch) error {
	a, c := p.Amp(), p.Cabinet()
	c.SetLinked(false)
	return errors.Join(
		a.SetModel(s.model), a.SetGainSetting(s.mode), a.Set(amp.Gain, s.gain),
		a.Set(amp.Level, s.level), a.Set(amp.SoloLevel, s.soloLevel), a.SetSoloEnabled(s.solo),
		a.Set(amp.Bass, s.tone[0]), a.Set(amp.Middle, s.tone[1]), a.Set(amp.Treble, s.tone[2]),
		c.SetOutputMode(cabinet.Stereo), c.SetAdjust(cabinet.MinAdjust),
		c.SetSelection(cabinet.A, s.cabinet), c.SetSelection(cabinet.B, cabinet.Thru),
		c.SetMicLevel(cabinet.A, cabinet.MaxLevel), c.SetMicLevel(cabinet.B, cabinet.MaxLevel),
		c.SetDirectMix(cabinet.A, cabinet.MinLevel), c.SetDirectMix(cabinet.B, cabinet.MinLevel),
		p.EQ().SetLinked(false), p.EQ().SetEnabled(eq.A, false), p.EQ().SetEnabled(eq.B, false),
		p.SendReturn().SetEnabled(false), p.Ambience().SetType(ambience.Thru),
		p.NoiseSuppressor().Set(noisesuppressor.Threshold, noisesuppressor.ThresholdOff))
}
