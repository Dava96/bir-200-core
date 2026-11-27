package ambience_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Dava96/bir-200-core/ambience"
)

func TestPatchValues(t *testing.T) {
	for _, tc := range []struct {
		hex      string
		mode     ambience.Mode
		kind     ambience.ReverbType
		duration time.Duration
		tone     int8
		level    uint8
	}{
		{"00 03 1A 32 19", ambience.Stereo, ambience.Hall, 2600 * time.Millisecond, 0, 25},
		{"01 02 64 64 64", ambience.DualMono, ambience.Studio, 10 * time.Second, 50, 100},
		{"00 01 01 00 00", ambience.Stereo, ambience.Room, 100 * time.Millisecond, -50, 0},
		{"01 00 23 64 32", ambience.DualMono, ambience.Thru, 3500 * time.Millisecond, 50, 50},
	} {
		t.Run(tc.hex, func(t *testing.T) {
			want := strings.Fields(tc.hex)
			block, err := ambience.Decode(want)
			if err != nil {
				t.Fatal(err)
			}
			if got, err := block.Mode(); err != nil || got != tc.mode {
				t.Fatal("mode", got, err)
			}
			if got, err := block.Type(); err != nil || got != tc.kind {
				t.Fatal("type", got, err)
			}
			if got, err := block.Time(); err != nil || got != tc.duration {
				t.Fatal("time", got, err)
			}
			if got, err := block.Tone(); err != nil || got != tc.tone {
				t.Fatal("tone", got, err)
			}
			if got, err := block.EffectLevel(); err != nil || got != tc.level {
				t.Fatal("level", got, err)
			}
			var edited ambience.Block
			for _, err := range []error{edited.SetMode(tc.mode), edited.SetType(tc.kind), edited.SetTime(tc.duration), edited.SetTone(int(tc.tone)), edited.SetEffectLevel(int(tc.level))} {
				if err != nil {
					t.Fatal(err)
				}
			}
			out := make([]string, len(want))
			if err := edited.EncodeInto(out); err != nil || !slices.Equal(out, want) {
				t.Fatal(out, err)
			}
		})
	}
}

func TestUnknownAndInvalidValues(t *testing.T) {
	out := strings.Fields("ff fe 00 fd fc extension")
	b, err := ambience.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	_, modeErr := b.Mode()
	_, typeErr := b.Type()
	_, timeErr := b.Time()
	_, toneErr := b.Tone()
	_, levelErr := b.EffectLevel()
	for _, err := range []error{modeErr, typeErr, timeErr, toneErr, levelErr} {
		if err == nil {
			t.Fatal("accepted unknown byte")
		}
	}
	before := b
	for _, err := range []error{
		b.SetMode(ambience.DualMono + 1), b.SetType(ambience.Hall + 1),
		b.SetTime(ambience.MinTime - ambience.TimeStep), b.SetTime(ambience.MaxTime + ambience.TimeStep), b.SetTime(ambience.MinTime + time.Millisecond),
		b.SetTone(ambience.MinTone - 1), b.SetTone(ambience.MaxTone + 1), b.SetEffectLevel(ambience.MinLevel - 1), b.SetEffectLevel(ambience.MaxLevel + 1),
	} {
		if err == nil {
			t.Fatal("accepted invalid edit")
		}
	}
	if before != b {
		t.Fatal("rejected edit changed block")
	}
	if err := b.SetTone(0); err != nil {
		t.Fatal(err)
	}
	if err := b.EncodeInto(out[:1]); err == nil || out[0] != "ff" {
		t.Fatal("short destination", out, err)
	}
	if err := b.EncodeInto(out); err != nil || !slices.Equal(out, strings.Fields("ff fe 00 32 fc extension")) {
		t.Fatal(out, err)
	}
}
