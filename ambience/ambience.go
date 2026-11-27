// Package ambience handles the IR-200's per-patch reverb settings.
package ambience

import (
	"fmt"
	"time"
)

// Key identifies the ambience block in an encoded patch.
const Key = "PATCH%AMB"

// Mode is the reverb routing mode.
type Mode uint8

// The available stereo and dual-mono configurations.
const (
	Stereo Mode = iota
	DualMono
)

// ReverbType identifies a reverb algorithm or bypass.
type ReverbType uint8

// Reverb types supported by the pedal.
const (
	Thru ReverbType = iota
	Room
	Studio
	Hall
)

// Device limits for reverb duration, tone and effect level.
const (
	TimeStep = 100 * time.Millisecond
	MinTime  = TimeStep
	MaxTime  = 10 * time.Second
	MinTone  = -50
	MaxTone  = 50
	MinLevel = 0
	MaxLevel = 100
)

// Mode returns the stored routing mode.
func (b Block) Mode() (Mode, error) {
	raw, err := b.read(modeOffset, byte(Stereo), byte(DualMono))
	return Mode(raw), err
}

// SetMode selects stereo or dual-mono routing.
func (b *Block) SetMode(mode Mode) error {
	if mode > DualMono {
		return fmt.Errorf("%s: unknown mode %d", Key, mode)
	}
	b.data[modeOffset] = byte(mode)
	return nil
}

// Type returns the selected reverb algorithm or Thru.
func (b Block) Type() (ReverbType, error) {
	raw, err := b.read(typeOffset, byte(Thru), byte(Hall))
	return ReverbType(raw), err
}

// SetType chooses the reverb algorithm. Use Thru to bypass the effect.
func (b *Block) SetType(kind ReverbType) error {
	if kind > Hall {
		return fmt.Errorf("%s: unknown reverb type %d", Key, kind)
	}
	b.data[typeOffset] = byte(kind)
	return nil
}

// Time returns the reverb duration as a time.Duration.
func (b Block) Time() (time.Duration, error) {
	raw, err := b.read(timeOffset, byte(MinTime/TimeStep), byte(MaxTime/TimeStep))
	return time.Duration(raw) * TimeStep, err
}

// SetTime accepts durations from 100 milliseconds to 10 seconds in steps of
// 100 milliseconds.
func (b *Block) SetTime(value time.Duration) error {
	if value < MinTime || value > MaxTime || value%TimeStep != 0 {
		return fmt.Errorf("%s: time %s must be within %s..%s in steps of %s", Key, value, MinTime, MaxTime, TimeStep)
	}
	b.data[timeOffset] = byte(value / TimeStep)
	return nil
}

// Tone returns the signed tone setting, from -50 to +50.
func (b Block) Tone() (int8, error) {
	raw, err := b.read(toneOffset, 0, MaxTone-MinTone)
	if err != nil {
		return 0, err
	}
	return int8(int(raw) + MinTone), nil
}

// SetTone sets the reverb tone within -50 to +50.
func (b *Block) SetTone(value int) error {
	if value < MinTone || value > MaxTone {
		return fmt.Errorf("%s: tone %d outside %d..%d", Key, value, MinTone, MaxTone)
	}
	b.data[toneOffset] = byte(value - MinTone)
	return nil
}

// EffectLevel returns the reverb level on the device's 0 to 100 scale.
func (b Block) EffectLevel() (uint8, error) { return b.read(levelOffset, MinLevel, MaxLevel) }

// SetEffectLevel sets the reverb level on a scale from 0 to 100.
func (b *Block) SetEffectLevel(value int) error {
	if value < MinLevel || value > MaxLevel {
		return fmt.Errorf("%s: effect level %d outside %d..%d", Key, value, MinLevel, MaxLevel)
	}
	b.data[levelOffset] = byte(value)
	return nil
}
