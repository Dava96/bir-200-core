package main

import (
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

const (
	requiredArguments    = 2
	usageExitCode        = 2
	outputPermissions    = 0o644
	directoryPermissions = 0o755
)

type calibration struct {
	AmpHz  []float64             `json:"ampHz"`
	Amp    map[string]*ampAnchor `json:"amp"`
	Volume map[string]int16      `json:"volume"`
	CabHz  []float64             `json:"cabHz"`
	Cab    map[int][]int16       `json:"cab"`
}

func main() {
	flag.Usage = func() {
		_, _ = fmt.Fprintln(flag.CommandLine.Output(), "Usage: build-response-calibration <research-directory> <output.json.gz>")
	}
	flag.Parse()
	if flag.NArg() != requiredArguments {
		flag.Usage()
		os.Exit(usageExitCode)
	}
	if err := build(flag.Arg(0), flag.Arg(1)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func build(root, output string) error {
	research := measurements(root)
	amps, err := research.amplifiers()
	if err != nil {
		return err
	}
	offsets, err := research.volumeOffsets(amps.models)
	if err != nil {
		return err
	}
	cabHz, cabinets, err := research.cabinets()
	if err != nil {
		return err
	}
	data := calibration{amps.frequencies, amps.anchors, offsets, cabHz, cabinets}
	return writeCalibration(output, data)
}

func writeCalibration(output string, data calibration) error {
	if err := os.MkdirAll(filepath.Dir(output), directoryPermissions); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(output), ".calibration-*.json.gz")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	archive := gzip.NewWriter(file)
	if err := errors.Join(json.NewEncoder(archive).Encode(data), archive.Close(), file.Close()); err != nil {
		return err
	}
	if err := os.Chmod(file.Name(), outputPermissions); err != nil {
		return err
	}
	return os.Rename(file.Name(), output)
}
