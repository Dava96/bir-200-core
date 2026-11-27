package ambience

import (
	"fmt"
	"time"
)

const Key = "PATCH%AMB"

type Mode uint8

const (
	Stereo Mode = iota
	DualMono
)

type ReverbType uint8

const (
	Thru ReverbType = iota
	Room
	Studio
	Hall
)

const (
	TimeStep = 100 * time.Millisecond
	MinTime  = TimeStep
	MaxTime  = 10 * time.Second
	MinTone  = -50
	MaxTone  = 50
	MinLevel = 0
	MaxLevel = 100
)

func (b Block) Mode() (Mode, error) {
	raw, err := b.read(modeOffset, byte(Stereo), byte(DualMono))
	return Mode(raw), err
}

func (b *Block) SetMode(mode Mode) error {
	if mode > DualMono {
		return fmt.Errorf("%s: unknown mode %d", Key, mode)
	}
	b.data[modeOffset] = byte(mode)
	return nil
}

func (b Block) Type() (ReverbType, error) {
	raw, err := b.read(typeOffset, byte(Thru), byte(Hall))
	return ReverbType(raw), err
}

func (b *Block) SetType(kind ReverbType) error {
	if kind > Hall {
		return fmt.Errorf("%s: unknown reverb type %d", Key, kind)
	}
	b.data[typeOffset] = byte(kind)
	return nil
}

func (b Block) Time() (time.Duration, error) {
	raw, err := b.read(timeOffset, byte(MinTime/TimeStep), byte(MaxTime/TimeStep))
	return time.Duration(raw) * TimeStep, err
}

func (b *Block) SetTime(value time.Duration) error {
	if value < MinTime || value > MaxTime || value%TimeStep != 0 {
		return fmt.Errorf("%s: time %s must be within %s..%s in steps of %s", Key, value, MinTime, MaxTime, TimeStep)
	}
	b.data[timeOffset] = byte(value / TimeStep)
	return nil
}

func (b Block) Tone() (int8, error) {
	raw, err := b.read(toneOffset, 0, MaxTone-MinTone)
	if err != nil {
		return 0, err
	}
	return int8(int(raw) + MinTone), nil
}

func (b *Block) SetTone(value int) error {
	if value < MinTone || value > MaxTone {
		return fmt.Errorf("%s: tone %d outside %d..%d", Key, value, MinTone, MaxTone)
	}
	b.data[toneOffset] = byte(value - MinTone)
	return nil
}

func (b Block) EffectLevel() (uint8, error) { return b.read(levelOffset, MinLevel, MaxLevel) }

func (b *Block) SetEffectLevel(value int) error {
	if value < MinLevel || value > MaxLevel {
		return fmt.Errorf("%s: effect level %d outside %d..%d", Key, value, MinLevel, MaxLevel)
	}
	b.data[levelOffset] = byte(value)
	return nil
}
