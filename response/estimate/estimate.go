// Package estimate predicts the amp and cabinet response from IR-200 bench calibration.
package estimate

import (
	"fmt"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/response"
)

// Result holds the amp and cabinet estimates and the amp cascaded with each
// cabinet. A nil curve means the corresponding estimate is unavailable.
// Unusable points mark gaps in a curve.
type Result struct {
	Amp, CabA, CabB, PathA, PathB response.Curve
}

// Patch estimates the response of the supplied blocks under the USB reference
// stimulus. Either block may be nil. Cabinet estimates use the stored settings
// for each channel. User IR slots have no factory calibration.
//
// Patch leaves the blocks unchanged and requires no backup or device access.
func Patch(amplifier *amp.Block, cabinets *cabinet.Block) (Result, error) {
	a, err := readAmp(amplifier)
	if err != nil {
		return Result{}, fmt.Errorf("amp settings: %w", err)
	}
	ca, err := readCabinet(cabinets, cabinet.A)
	if err != nil {
		return Result{}, fmt.Errorf("cabinet A settings: %w", err)
	}
	cb, err := readCabinet(cabinets, cabinet.B)
	if err != nil {
		return Result{}, fmt.Errorf("cabinet B settings: %w", err)
	}
	data, err := loadCalibration()
	if err != nil {
		return Result{}, fmt.Errorf("load response calibration: %w", err)
	}
	ampCurve := data.amplifier(a)
	cabA, cabB := data.cabinet(ca), data.cabinet(cb)
	return Result{
		Amp: ampCurve, CabA: cabA, CabB: cabB,
		PathA: cascade(ampCurve, cabA), PathB: cascade(ampCurve, cabB),
	}, nil
}

type ampSettings struct {
	Model, GainMode, Gain, Bass, Middle, Treble, Level, SoloLevel int
	Solo                                                          bool
}

func readAmp(block *amp.Block) (*ampSettings, error) {
	if block == nil {
		return nil, nil
	}
	var settings ampSettings
	fields := [...]struct {
		parameter amp.Parameter
		value     *int
	}{
		{amp.ModelType, &settings.Model}, {amp.GainSwitch, &settings.GainMode},
		{amp.Gain, &settings.Gain}, {amp.Bass, &settings.Bass}, {amp.Middle, &settings.Middle},
		{amp.Treble, &settings.Treble}, {amp.Level, &settings.Level}, {amp.SoloLevel, &settings.SoloLevel},
	}
	for _, field := range fields {
		value, err := block.Value(field.parameter)
		if err != nil {
			return nil, err
		}
		*field.value = value
	}
	solo, err := block.SoloEnabled()
	if err != nil {
		return nil, err
	}
	settings.Solo = solo
	return &settings, nil
}

func cascade(first, second response.Curve) response.Curve {
	if len(first) == 0 || len(second) == 0 {
		return nil
	}
	return first.Cascade(second)
}
