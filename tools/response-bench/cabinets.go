package main

import (
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"path/filepath"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/response"
)

const (
	cabinetPeriod        = 8192
	cabinetMaxHz         = 20000
	cabinetsPerReference = 12
	magnitudeDB          = 20
	degreesPerHalfTurn   = 180
)

func denseCabinetStimulus() (response.Stimulus, error) {
	const rate = response.IR200SampleRate
	const count = cabinetMaxHz * cabinetPeriod / rate
	bins := make([]int, count)
	for i := range bins {
		bins[i] = i + 1
	}
	pcm := make([]float64, cabinetPeriod)
	var peak float64
	for frame := range pcm {
		t := 2 * math.Pi * float64(frame) / cabinetPeriod
		for i, bin := range bins {
			phase := -math.Pi * float64(i*(i-1)) / count
			pcm[frame] += math.Cos(t*float64(bin) + phase)
		}
		peak = max(peak, math.Abs(pcm[frame]))
	}
	for frame := range pcm {
		pcm[frame] *= cabinetDrive / peak
	}
	return response.FromPCM(rate, pcm, bins)
}

func (b bench) cabinets() (err error) {
	output := b.csv(filepath.Join(cabinetDirectory, "dense-factory-cabinet-responses.csv"),
		"cabinet_selection", "cabinet", "frequency_hz", "response_db", "relative_phase_deg")
	defer func() { err = errors.Join(err, output.close()) }()
	if output.err != nil {
		return output.err
	}
	start := setting{model: amp.Thru, mode: amp.GainLow, gain: lowGain, tone: neutralTone, level: center, soloLevel: center}
	before, err := b.cabinetCurve(start, cabinet.Thru)
	if err != nil {
		return err
	}
	for first := cabinet.FirstFactory; first <= cabinet.LastFactory; first += cabinetsPerReference {
		last := min(first+cabinetsPerReference-1, cabinet.LastFactory)
		curves := make([]response.StereoCurve, 0, last-first+1)
		for selection := first; selection <= last; selection++ {
			curve, err := b.cabinetCurve(start, selection)
			if err != nil {
				return err
			}
			curves = append(curves, curve)
		}
		after, err := b.cabinetCurve(start, cabinet.Thru)
		if err != nil {
			return err
		}
		for i, curve := range curves {
			selection := first + cabinet.Selection(i)
			weight := float64(i+1) / float64(len(curves)+1)
			for j, point := range curve {
				db, phase, usable := relativeCabinet(point, before[j], after[j], weight)
				output.write([]string{integer(int(selection)), selection.String(), number(point.Hz),
					optional(db, usable), optional(phase, usable)})
			}
		}
		if output.err != nil {
			return output.err
		}
		before = after
	}
	return nil
}

func (b bench) cabinetCurve(s setting, selection cabinet.Selection) (response.StereoCurve, error) {
	s.cabinet = selection
	result, err := b.capture(s, b.cabinetStimulus)
	if err != nil {
		return nil, err
	}
	if len(result.Stereo) == 0 || result.Channels[0].Clipped || result.Channels[1].Clipped {
		return nil, fmt.Errorf("cabinet %d has no stereo response or the capture clipped", selection)
	}
	return result.Stereo, nil
}

func relativeCabinet(point, first, last response.StereoPoint, weight float64) (float64, float64, bool) {
	measured, usable := point.Complex()
	before, beforeOK := first.Complex()
	after, afterOK := last.Complex()
	reference := before*complex(1-weight, 0) + after*complex(weight, 0)
	if !usable || !beforeOK || !afterOK || reference == 0 || measured == 0 {
		return 0, 0, false
	}
	corrected := measured / reference
	return magnitudeDB * math.Log10(cmplx.Abs(corrected)), degreesPerHalfTurn * cmplx.Phase(corrected) / math.Pi, true
}
