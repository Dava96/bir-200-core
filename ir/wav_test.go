package ir

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func waveFixture(tag, bits, channels uint16, rate uint32, samples []byte) []byte {
	frame := channels * bits / bitsPerByte
	f := make([]byte, pcmFormatSize)
	binary.LittleEndian.PutUint16(f, tag)
	binary.LittleEndian.PutUint16(f[2:], channels)
	binary.LittleEndian.PutUint32(f[4:], rate)
	binary.LittleEndian.PutUint32(f[8:], rate*uint32(frame))
	binary.LittleEndian.PutUint16(f[12:], frame)
	binary.LittleEndian.PutUint16(f[14:], bits)
	out := []byte("RIFF\x00\x00\x00\x00WAVE")
	chunk := func(key string, data []byte) {
		out = append(out, key...)
		out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
		out = append(out, data...)
		if len(data)%2 != 0 {
			out = append(out, 0)
		}
	}
	chunk("JUNK", []byte{7})
	chunk("fmt ", f)
	chunk("data", samples)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-chunkHeaderSize))
	return out
}

func TestWAVNumericFormats(t *testing.T) {
	for _, tc := range []struct {
		tag, bits uint16
		rate      uint32
		sample    []byte
		want      float64
	}{
		{wavPCM, 8, 44100, []byte{128}, 0},
		{wavPCM, 8, 48000, []byte{0}, -1},
		{wavPCM, 32, 96000, []byte{0, 0, 0, 128}, -1},
		{wavPCM, 16, 44100, []byte{0, 128}, -1},
		{wavPCM, 24, 48000, []byte{0, 0, 128}, -1},
		{wavPCM, 24, 48000, []byte{255, 255, 127}, 1 - 1.0/(1<<23)},
		{wavFloat, 32, 96000, binary.LittleEndian.AppendUint32(nil, math.Float32bits(.75)), .75},
	} {
		w, err := parseWAV(waveFixture(tc.tag, tc.bits, 1, tc.rate, tc.sample))
		if err != nil {
			t.Fatal(err)
		}
		got, err := w.sample(0)
		if err != nil || got != tc.want {
			t.Fatalf("bits %d sample %v, %v", tc.bits, got, err)
		}
	}
}

func TestInvalidWAV(t *testing.T) {
	valid := waveFixture(wavPCM, 16, 1, 48000, make([]byte, 128))
	for _, data := range [][]byte{nil, valid[:11], valid[:len(valid)-2],
		waveFixture(wavPCM, 16, 1, 22050, make([]byte, 16)),
		waveFixture(wavPCM, 16, 3, 48000, make([]byte, 18)),
		waveFixture(6, 8, 1, 48000, make([]byte, 16)),
		waveFixture(wavPCM, 16, 1, 48000, []byte{0}), valid,
		waveFixture(wavFloat, 32, 1, 96000, binary.LittleEndian.AppendUint32(nil, math.Float32bits(float32(math.Inf(1))))),
	} {
		if _, err := ConvertWAV(data, 0); err == nil {
			t.Fatal("accepted malformed, silent or unsupported WAV")
		}
	}
	for _, channel := range []int{-1, 1} {
		if _, err := ConvertWAV(valid, channel); err == nil {
			t.Fatal("accepted invalid channel", channel)
		}
	}
}
func TestStereoRightUsesLeftOnset(t *testing.T) {
	const frames = 512
	const lead = 13
	framesPCM := make([]byte, frames*4)
	rightPCM := make([]byte, frames*2)
	for i := range frames {
		v := int16(9000)
		if i%10 >= 5 {
			v = -v
		}
		binary.LittleEndian.PutUint16(framesPCM[i*4+2:], uint16(v))
		if i >= lead {
			binary.LittleEndian.PutUint16(framesPCM[i*4:], uint16(v))
			binary.LittleEndian.PutUint16(rightPCM[i*2:], uint16(v))
		}
	}
	right, err := ConvertWAV(waveFixture(wavPCM, 16, 2, 48000, framesPCM), 1)
	if err != nil {
		t.Fatal(err)
	}
	mono, err := ConvertWAV(waveFixture(wavPCM, 16, 1, 48000, rightPCM), 0)
	if err != nil || !bytes.Equal(right, mono) {
		t.Fatal("right channel used a different onset", err)
	}
	delay := math.Float32frombits(binary.LittleEndian.Uint32(right[len(right)-8:]))
	if delay != 26 {
		t.Fatalf("96 kHz onset delay was %v frames", delay)
	}
}
