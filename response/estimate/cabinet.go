package estimate

import (
	"math"

	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/response"
)

const (
	decibelBase        = 10
	cabinetSampleWidth = 2
	minHz              = 20
	maxHz              = 20000
	degreesPerHalfTurn = 180
	amplitudeDB        = 20
	minAmplitude       = 0.00001
	mixFullScale       = 100
)

type cabinetSettings struct {
	Selection cabinet.Selection
	MicLevel  uint8
	DirectMix uint8
}

func readCabinet(block *cabinet.Block, channel cabinet.Channel) (*cabinetSettings, error) {
	if block == nil {
		return nil, nil
	}
	selection, err := block.Selection(channel)
	if err != nil {
		return nil, err
	}
	micLevel, err := block.MicLevel(channel)
	if err != nil {
		return nil, err
	}
	directMix, err := block.DirectMix(channel)
	if err != nil {
		return nil, err
	}
	return &cabinetSettings{selection, micLevel, directMix}, nil
}

func flatCurve() response.Curve {
	return response.Curve{{Hz: minHz, Usable: true}, {Hz: maxHz, Usable: true}}
}

func mixedCabinet(db, phase float64, c cabinetSettings) float64 {
	wet := math.Pow(decibelBase, db/amplitudeDB) * float64(c.MicLevel) / mixFullScale
	dry := float64(c.DirectMix) / mixFullScale
	sine, cosine := math.Sincos(phase * math.Pi / degreesPerHalfTurn)
	return amplitudeDB * math.Log10(max(minAmplitude, math.Hypot(dry+wet*cosine, wet*sine)))
}

func (data *calibration) cabinet(c *cabinetSettings) response.Curve {
	if c == nil {
		return nil
	}
	if c.Selection == cabinet.Thru {
		return flatCurve()
	}
	packed := data.Cab[int(c.Selection)]
	if len(packed) == 0 {
		return nil
	}
	if c.MicLevel == 0 {
		db := amplitudeDB * math.Log10(max(minAmplitude, float64(c.DirectMix)/mixFullScale))
		return response.Curve{{Hz: minHz, DB: db, Usable: true}, {Hz: maxHz, DB: db, Usable: true}}
	}
	return curveFor(data.CabHz, func(i int) (float64, bool) {
		db, valid := packedAt(packed, i*cabinetSampleWidth)
		if !valid {
			return 0, false
		}
		if c.DirectMix == 0 {
			return db + amplitudeDB*math.Log10(float64(c.MicLevel)/mixFullScale), true
		}
		phase, valid := packedAt(packed, i*cabinetSampleWidth+1)
		return mixedCabinet(db, phase, *c), valid
	})
}
