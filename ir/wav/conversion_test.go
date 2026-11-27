package wav

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestTailModelAndPackedTapPositions(t *testing.T) {
	samples := []float64{1, 0, -0.5, 0, 0.25, 0, -0.125, 0, 0.0625, 0, -0.03125, 0, 0.015625, 0, -0.0078125}
	last := selectImpulseResponseTaps(samples)
	if last != 14 {
		t.Fatalf("last active frame = %d", last)
	}
	model := modelImpulseResponseTail(samples, last)
	if model.end[0] != 14 || model.start[0] != 2 {
		t.Fatalf("first tail section has endpoint %d and source %d", model.end[0], model.start[0])
	}
	expectedGain := 0.0078125 / (0.5 + 0.25 + 0.125 + 0.0625 + 0.03125 + 0.015625)
	if model.gain[0] != expectedGain {
		t.Fatalf("first tail gain = %g, want %g", model.gain[0], expectedGain)
	}
	raw, err := model.encode(samples, 3)
	if err != nil {
		t.Fatal(err)
	}
	word := func(i int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(raw[i*4:])) }
	for i := range 7 {
		if got := word(i); got != float32(samples[2*i]) {
			t.Fatalf("coefficient %d = %g", i, got)
		}
		if got := word(1640 + i); got != float32(i)/8192 {
			t.Fatalf("position %d = %g", i, got)
		}
	}
	if word(7) != 0 || word(1647) != 0.2490234375 || word(3280) != 12 || word(3304) != 2.0/16384 || word(3352) != 3 || word(3353) != 1 {
		t.Fatalf("incorrect padding, metadata or footer")
	}
}

func TestOversubscribedTapSelection(t *testing.T) {
	samples := make([]float64, 4080)
	for i := range samples {
		if i%2 == 0 {
			samples[i] = float64(i+1) / 4080
		}
	}
	selectImpulseResponseTaps(samples)
	count := 0
	for _, v := range samples {
		if v != 0 {
			count++
		}
	}
	if count != 1640 || samples[798] != 0 || samples[800] == 0 {
		t.Fatalf("retained %d taps, boundary %g/%g", count, samples[798], samples[800])
	}
}
func TestUnitImpulseRetainsDirectTap(t *testing.T) {
	for _, rate := range []int{44100, 48000, 96000} {
		samples := make([]float64, 512)
		samples[0] = 1
		data, err := convertSamples(samples, rate, 0)
		if err != nil {
			t.Fatal(err)
		}
		direct := math.Float32frombits(binary.LittleEndian.Uint32(data))
		if direct < 0.9 || direct > 1.1 {
			t.Fatalf("%d Hz impulse direct tap = %g", rate, direct)
		}
	}
}
func TestInvalidTapModel(t *testing.T) {
	var empty tail
	if _, err := empty.encode([]float64{1}, 0); err == nil {
		t.Fatal("encoded an empty filter")
	}
	tooMany := make([]float64, tapCount+1)
	for i := range tooMany {
		tooMany[i] = 1
	}
	oversized := tail{}
	oversized.end[0] = len(tooMany)
	if _, err := oversized.encode(tooMany, 0); err == nil {
		t.Fatal("encoded an oversized filter")
	}
}
