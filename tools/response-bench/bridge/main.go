//go:build windows && cgo && ir200bench

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"time"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/pedal"
	"gitlab.com/gomidi/midi/v2/drivers/rtmididrv"
)

const (
	restoreAttempts = 3
	editTimeout     = 10 * time.Second
)

type setting struct {
	Model                                        amp.Model
	Switch                                       amp.GainSetting
	CabA, CabB                                   cabinet.Selection
	Gain, Bass, Middle, Treble, Level, SoloLevel int
	Solo                                         bool
}

func run() (result error) {
	driver, err := rtmididrv.New()
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, driver.Close()) }()
	s, err := pedal.Connect(driver)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, s.Close()) }()
	ctx := context.Background()
	memory, original, err := s.ReadLive(ctx)
	if err != nil {
		return err
	}
	originalBlocks, err := original.Encode()
	if err != nil {
		return err
	}
	stored, err := s.ReadMemory(ctx, memory)
	if err != nil {
		return err
	}
	storedBlocks, err := stored.Encode()
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	catalog := make([]string, cabinet.LastFactory+1)
	for position := cabinet.Thru; position <= cabinet.LastFactory; position++ {
		catalog[position] = position.String()
	}
	if err := encoder.Encode(map[string]any{"memory": memory, "original": originalBlocks, "catalog": catalog, "firstCelestion": cabinet.FirstCelestion}); err != nil {
		return err
	}
	dirty := false
	defer func() {
		if !dirty {
			return
		}
		var restoreErr error
		for attempts := 0; attempts < restoreAttempts; attempts++ {
			restoreCtx, cancel := context.WithTimeout(ctx, editTimeout)
			restoreErr = s.EditLive(restoreCtx, memory, func(p *bank.Patch) error { *p = *original; return nil })
			cancel()
			if restoreErr == nil {
				break
			}
		}
		if restoreErr != nil {
			result = errors.Join(result, fmt.Errorf("restore live patch: %w", restoreErr))
			return
		}
		selected, live, err := s.ReadLive(ctx)
		if err != nil {
			result = errors.Join(result, err)
			return
		}
		got, err := live.Encode()
		if err != nil || selected != memory || !reflect.DeepEqual(got, originalBlocks) {
			result = errors.Join(result, fmt.Errorf("live restoration verification failed: %v", err))
			return
		}
		currentStored, err := s.ReadMemory(ctx, memory)
		if err != nil {
			result = errors.Join(result, err)
			return
		}
		gotStored, err := currentStored.Encode()
		if err != nil || !reflect.DeepEqual(gotStored, storedBlocks) {
			result = errors.Join(result, fmt.Errorf("stored patch verification failed: %v", err))
			return
		}
		result = errors.Join(result, encoder.Encode(map[string]any{"restored": true, "storedVerified": true, "memory": memory}))
	}()
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		if strings.TrimSpace(in.Text()) == "done" {
			return nil
		}
		var requested setting
		if err := json.Unmarshal(in.Bytes(), &requested); err != nil {
			return err
		}
		dirty = true
		editCtx, cancel := context.WithTimeout(ctx, editTimeout)
		err := s.EditLive(editCtx, memory, func(p *bank.Patch) error {
			a := p.Amp()
			p.Cabinet().SetLinked(false)
			return errors.Join(a.SetModel(requested.Model), a.Set(amp.Gain, requested.Gain),
				a.SetGainSetting(requested.Switch), a.Set(amp.Level, requested.Level), a.Set(amp.SoloLevel, requested.SoloLevel),
				a.Set(amp.Bass, requested.Bass), a.Set(amp.Middle, requested.Middle), a.Set(amp.Treble, requested.Treble),
				a.SetSoloEnabled(requested.Solo), p.Cabinet().SetOutputMode(cabinet.Stereo),
				p.Cabinet().SetSelection(cabinet.A, requested.CabA), p.Cabinet().SetSelection(cabinet.B, requested.CabB),
				p.Cabinet().SetMicLevel(cabinet.A, cabinet.MaxLevel), p.Cabinet().SetMicLevel(cabinet.B, cabinet.MaxLevel),
				p.Cabinet().SetDirectMix(cabinet.A, cabinet.MinLevel), p.Cabinet().SetDirectMix(cabinet.B, cabinet.MinLevel), p.Cabinet().SetAdjust(cabinet.MinAdjust),
				p.EQ().SetLinked(false), p.EQ().SetEnabled(eq.A, false), p.EQ().SetEnabled(eq.B, false),
				p.SendReturn().SetEnabled(false), p.Ambience().SetType(ambience.Thru),
				p.NoiseSuppressor().Set(noisesuppressor.Threshold, noisesuppressor.ThresholdOff))
		})
		cancel()
		if err != nil {
			return err
		}
		if err := encoder.Encode(json.RawMessage(in.Bytes())); err != nil {
			return err
		}
	}
	return in.Err()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
