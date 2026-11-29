package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/response"
)

const (
	ampDrive            = .020
	cabinetDrive        = .105
	center              = 50
	minControl          = 0
	maxControl          = 100
	quarter             = 25
	threeQuarters       = 75
	lowGain             = 20
	midGain             = 60
	highGain            = 120
	gridUpperGain       = 90
	maxPeak             = .98
	stereoChannels      = 2
	toneDirectory       = "tone-controls-by-gain-and-solo"
	previewDirectory    = "tone-preview-validation"
	correctionDirectory = "tone-interaction-corrections"
	cabinetDirectory    = "dense-response-retest"
	middleDirectory     = "gain-60-middle"
)

var models = [...]string{
	amp.Thru: "THRU", amp.Natural: "NATURAL", amp.JC120: "JC-120",
	amp.TwinCombo: "TWIN COMBO", amp.DiamondAmp: "DIAMOND AMP", amp.TweedCombo: "TWEED COMBO",
	amp.XHiGain: "X-HI GAIN", amp.BritishStack: "BRITISH STACK", amp.BgrUbMetal: "BGR UB METAL",
	amp.NaturalBass: "NATURAL BASS", amp.XDriveBass: "X-DRIVE BASS", amp.ConcertBass: "CONCERT BASS",
}

var modes = [...]string{amp.GainLow: "LOW", amp.GainMiddle: "MIDDLE", amp.GainHigh: "HIGH"}

type toneSettings [3]int

var neutralTone = toneSettings{center, center, center}
var toneLabels = [...]string{"Bass", "Middle", "Treble"}

type setting struct {
	model                  amp.Model
	mode                   amp.GainSetting
	cabinet                cabinet.Selection
	gain, level, soloLevel int
	tone                   toneSettings
	solo                   bool
}

func (s setting) labels() []string {
	return []string{models[s.model], integer(s.gain), modes[s.mode], integer(s.level), boolean(s.solo)}
}

type sampler func(setting, response.Stimulus) (response.Result, error)

type bench struct {
	output          string
	sample          sampler
	ampStimulus     response.Stimulus
	cabinetStimulus response.Stimulus
}

func runBench(output string, sample sampler) error {
	ampStimulus, err := response.Broadband(ampDrive)
	if err != nil {
		return err
	}
	cabinetStimulus, err := denseCabinetStimulus()
	if err != nil {
		return err
	}
	if err := os.Mkdir(output, outputPermissions); err != nil {
		return fmt.Errorf("create fresh bench output directory: %w", err)
	}
	b := bench{output, sample, ampStimulus, cabinetStimulus}
	for _, name := range []string{toneDirectory, previewDirectory, correctionDirectory, cabinetDirectory, middleDirectory} {
		if err := os.Mkdir(filepath.Join(output, name), outputPermissions); err != nil {
			return err
		}
	}
	manifest := struct {
		Models []string `json:"models"`
	}{models[:]}
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	const dataPermissions = 0o644
	if err := os.WriteFile(filepath.Join(output, toneDirectory, "manifest.json"), data, dataPermissions); err != nil {
		return err
	}
	for _, step := range []struct {
		name string
		run  func() error
	}{
		{"amp baseline and levels", b.baseline},
		{"tone controls and interactions", b.tones},
		{"factory cabinets", b.cabinets},
	} {
		fmt.Fprintln(os.Stderr, "Measuring", step.name)
		if err := step.run(); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}

type table struct {
	file *os.File
	rows *csv.Writer
	err  error
}

func (b bench) csv(name string, header ...string) *table {
	output := new(table)
	output.file, output.err = os.Create(filepath.Join(b.output, name))
	if output.err == nil {
		output.rows = csv.NewWriter(output.file)
		output.write(header)
	}
	return output
}

func (t *table) write(row []string) {
	if t.err == nil {
		t.err = t.rows.Write(row)
	}
}

func (t *table) close() error {
	if t.file == nil {
		return t.err
	}
	t.rows.Flush()
	return errors.Join(t.err, t.rows.Error(), t.file.Close())
}

func (b bench) capture(s setting, stimulus response.Stimulus) (response.Result, error) {
	result, err := b.sample(s, stimulus)
	if err != nil {
		return response.Result{}, fmt.Errorf("measure %s/%s gain %d, cabinet %d: %w", models[s.model], modes[s.mode], s.gain, s.cabinet, err)
	}
	if len(result.Channels) != stereoChannels {
		return response.Result{}, errors.New("the response bench requires stereo EFX capture")
	}
	return result, nil
}

func (b bench) representative(s setting) (response.Channel, error) {
	result, err := b.capture(s, b.ampStimulus)
	if err != nil {
		return response.Channel{}, err
	}
	left := result.Channels[0]
	left.Peak = max(left.Peak, result.Channels[1].Peak)
	left.Clipped = left.Clipped || result.Channels[1].Clipped
	return left, nil
}

func integer(v int) string { return strconv.Itoa(v) }

func number(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func boolean(v bool) string {
	if v {
		return "True"
	}
	return "False"
}

func valid(v bool) string {
	if v {
		return "1"
	}
	return "0"
}
