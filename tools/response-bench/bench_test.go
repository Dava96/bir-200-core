package main

import (
	"compress/gzip"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/response"
)

func TestBenchExportsCanBuildCalibration(t *testing.T) {
	dir := t.TempDir()
	exports := filepath.Join(dir, "exports")
	if err := runBench(exports, syntheticCapture); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(dir, "calibration.json.gz")
	cmd := exec.Command("go", "run", "../build-response-calibration", exports, output)
	if log, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build generated exports: %v\n%s", err, log)
	}
	file, err := os.Open(output)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	archive, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = archive.Close() }()
	var data struct {
		Amp    map[string]json.RawMessage
		Volume map[string]int16
		Cab    map[int][]int16
	}
	if err := json.NewDecoder(archive).Decode(&data); err != nil {
		t.Fatal(err)
	}
	const (
		expectedVolumeOffset = -2500
		factoryCount         = int(cabinet.LastFactory - cabinet.FirstFactory + 1)
	)
	if len(data.Amp) == 0 || data.Volume["1/1/amp/25"] != expectedVolumeOffset ||
		data.Volume["1/1/solo/25"] != expectedVolumeOffset || len(data.Cab) != factoryCount {
		t.Fatal("unexpected amp, volume or cabinet coverage in generated calibration")
	}
}

func syntheticCapture(s setting, stimulus response.Stimulus) (response.Result, error) {
	frequencies := stimulus.Frequencies()
	points := make([]response.Point, len(frequencies))
	stereo := make(response.StereoCurve, len(frequencies))
	level := s.level - center
	if s.solo {
		level += s.soloLevel - center
	}
	for i, hz := range frequencies {
		points[i] = response.Point{Hz: hz, GainDB: float64(level), Reading: response.Reading{LevelDBFS: float64(level)}}
		stereo[i] = response.StereoPoint{Hz: hz, Real: 1}
	}
	channel := response.Channel{Points: points}
	return response.Result{Channels: []response.Channel{channel, channel}, Stereo: stereo}, nil
}
