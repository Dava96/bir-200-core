package response

import (
	"math"
)

const (
	primaryFloorDBFS  = -105
	primaryMarginDB   = 15
	extendedFloorDBFS = -130
	extendedMarginDB  = 20
)

// Flags identifies why an individual reading was rejected. Multiple flags can
// be present. A reading is usable when Flags is zero.
type Flags uint8

const (
	BelowFloor Flags = 1 << iota
	BelowNoise
	Unstable
	RepeatMismatch
	Clipped
	UnqualifiedRepeat
)

// Reading describes one spectral peak. Levels are peak dBFS using a -300 dBFS
// reporting floor for digital zero and smaller values. RepeatDeltaDB is zero
// when no independent repeat was supplied. Extended marks newly admitted bins.
type Reading struct {
	LevelDBFS      float64
	NoiseDBFS      float64
	WindowSpreadDB float64
	RepeatDeltaDB  float64
	Flags          Flags
	Extended       bool
}

func qualify(signal, noise spectralBin, options Options) Reading {
	reading := Reading{LevelDBFS: signal.level, NoiseDBFS: noise.level, WindowSpreadDB: signal.spread}
	if signal.level <= options.FloorDBFS {
		reading.Flags |= BelowFloor
	}
	if signal.level-noise.level < options.NoiseMarginDB {
		reading.Flags |= BelowNoise
	}
	if signal.spread > options.ToleranceDB {
		reading.Flags |= Unstable
	}
	return reading
}

func qualifyRepeat(reading Reading, repeat spectralBin, hz float64, options Options) Reading {
	reading.RepeatDeltaDB = math.Abs(reading.LevelDBFS - repeat.level)
	if reading.RepeatDeltaDB > options.ToleranceDB {
		reading.Flags |= RepeatMismatch
	}
	const extendedMinHz, extendedMaxHz = 20, 40
	primaryRepeat := qualify(repeat, spectralBin{level: reading.NoiseDBFS}, options)
	if options.Extended && hz >= extendedMinHz && hz <= extendedMaxHz && reading.Flags&(Unstable|RepeatMismatch) == 0 {
		extendedOptions := options
		extendedOptions.FloorDBFS = extendedFloorDBFS
		extendedOptions.NoiseMarginDB = extendedMarginDB
		extendedRepeat := qualify(repeat, spectralBin{level: reading.NoiseDBFS}, extendedOptions)
		extendedReading := qualify(spectralBin{reading.LevelDBFS, reading.WindowSpreadDB}, spectralBin{level: reading.NoiseDBFS}, extendedOptions)
		if extendedReading.Flags == 0 && extendedRepeat.Flags == 0 && (reading.Flags != 0 || primaryRepeat.Flags != 0) {
			reading.Extended = true
			reading.Flags = 0
			return reading
		}
	}
	if primaryRepeat.Flags != 0 {
		reading.Flags |= UnqualifiedRepeat
	}
	return reading
}
