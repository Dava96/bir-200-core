package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
)

const (
	frequencyResponse = "frequency-response.csv"
	captureSummary    = "capture-summary.csv"
	frequencyColumn   = "frequency_hz"
	referenceLevel    = "50"
	thruModel         = "THRU"
	maxCapturePeak    = 0.98
	missing           = math.MinInt16
	calibrationScale  = 100
)

type measurements string

type csvRow struct {
	indexes map[string]int
	values  []string
	err     error
}

func (r *csvRow) text(name string) string {
	index, ok := r.indexes[name]
	if !ok {
		r.fail(fmt.Errorf("missing CSV column %q", name))
		return ""
	}
	return r.values[index]
}

func (r *csvRow) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func (r *csvRow) number(name string) float64 {
	value, err := strconv.ParseFloat(r.text(name), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		r.fail(fmt.Errorf("%s: expected a finite number, got %q", name, r.text(name)))
	}
	return value
}

func (r *csvRow) integer(name string) int {
	value, err := strconv.Atoi(r.text(name))
	if err != nil {
		r.fail(fmt.Errorf("%s: %w", name, err))
	}
	return value
}

func (r *csvRow) packed(name string) int16 {
	if r.text(name) == "" {
		return missing
	}
	return pack(r.number(name))
}

func pack(value float64) int16 {
	return int16(math.RoundToEven(value * calibrationScale))
}

func (m measurements) rows(name string, visit func(*csvRow)) error {
	path := filepath.Join(string(m), name)
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	indexes := make(map[string]int, len(header))
	for i, column := range header {
		indexes[column] = i
	}
	reader.ReuseRecord = true
	for {
		values, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		row := csvRow{indexes: indexes, values: values}
		visit(&row)
		if row.err != nil {
			line, _ := reader.FieldPos(0)
			return fmt.Errorf("%s:%d: %w", path, line, row.err)
		}
	}
}

type captureState struct {
	model, mode, solo, gain, level, soloLevel string
}

func (r *csvRow) state() captureState {
	return captureState{
		r.text("model"), r.text("gain_switch"), r.text("solo"),
		r.text("gain"), r.text("level"), r.text("solo_level"),
	}
}

func (m measurements) clipped(directory string) (map[captureState]bool, error) {
	clipped := make(map[captureState]bool)
	err := m.rows(filepath.Join(directory, captureSummary), func(r *csvRow) {
		if r.number("peak_full_scale") >= maxCapturePeak {
			clipped[r.state()] = true
		}
	})
	return clipped, err
}

func (r *csvRow) qualified(clipped map[captureState]bool) bool {
	return r.text("model") != thruModel && r.text("valid_left") == "1" && !clipped[r.state()]
}

func (r *csvRow) choice(value string, choices []string) int {
	for index, choice := range choices {
		if choice == value {
			return index
		}
	}
	r.fail(fmt.Errorf("unknown choice %q", value))
	return 0
}
