package estimate

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"sync"

	"github.com/Dava96/bir-200-core/response"
)

//go:embed calibration.json.gz
var compressedCalibration []byte

const (
	missing = -32768
	dbScale = 100
)

type ampAnchor struct {
	Level      int
	Base       []int16
	Tone       map[string][]int16
	Correction map[string][]int16
}

type calibration struct {
	AmpHz  []float64
	Amp    map[string]ampAnchor
	Volume map[string]int16
	CabHz  []float64
	Cab    map[int][]int16
}

var loadCalibration = sync.OnceValues(func() (*calibration, error) {
	input, err := gzip.NewReader(bytes.NewReader(compressedCalibration))
	if err != nil {
		return nil, err
	}
	defer func() { _ = input.Close() }()
	var data calibration
	if err := json.NewDecoder(input).Decode(&data); err != nil {
		return nil, err
	}
	return &data, nil
})

func curveFor(grid []float64, values func(int) (float64, bool)) response.Curve {
	points := make(response.Curve, len(grid))
	for i, hz := range grid {
		db, ok := values(i)
		points[i] = response.CurvePoint{Hz: hz, DB: db, Usable: ok}
	}
	return points
}
