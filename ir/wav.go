package ir

import (
	"encoding/binary"
	"fmt"
	"math"
)

const (
	riffHeaderSize          = 12
	chunkHeaderSize         = 8
	pcmFormatSize           = 16
	wavPCM                  = 1
	wavFloat                = 3
	monoChannels            = 1
	stereoChannels          = 2
	pcm8Bits                = 8
	pcm16Bits               = 16
	pcm24Bits               = 24
	pcm32Bits               = 32
	floatBits               = 32
	bitsPerByte             = 8
	rate44100               = 44100
	rate48000               = 48000
	rate96000               = 96000
	onsetThreshold          = 1.0 / 512
	impulseWindowsPerSecond = 2
)

type waveFile struct {
	rate          int
	channels      int
	sampleBytes   int
	floatingPoint bool
	data          []byte
}

func parseWAV(data []byte) (waveFile, error) {
	var w waveFile
	if len(data) < riffHeaderSize || string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return w, fmt.Errorf("expected a RIFF WAVE file")
	}
	length := int64(binary.LittleEndian.Uint32(data[4:8])) + chunkHeaderSize
	if length < riffHeaderSize || length > int64(len(data)) {
		return w, fmt.Errorf("invalid RIFF length %d", length)
	}
	var format []byte
	for rest := data[riffHeaderSize:length]; len(rest) > 0; {
		if len(rest) < chunkHeaderSize {
			return w, fmt.Errorf("incomplete WAV chunk header")
		}
		key := string(rest[:4])
		size := int64(binary.LittleEndian.Uint32(rest[4:8]))
		rest = rest[chunkHeaderSize:]
		if size > int64(len(rest)) {
			return w, fmt.Errorf("truncated WAV %q chunk", key)
		}
		switch key {
		case "fmt ":
			if format != nil {
				return w, fmt.Errorf("duplicate WAV format")
			}
			format = rest[:size]
		case "data":
			if w.data != nil {
				return w, fmt.Errorf("duplicate WAV data")
			}
			w.data = rest[:size]
		}
		rest = rest[size:]
		if size%2 != 0 && len(rest) > 0 {
			rest = rest[1:]
		}
	}
	if len(format) < pcmFormatSize || len(w.data) == 0 {
		return w, fmt.Errorf("missing WAV format or samples")
	}
	tag := binary.LittleEndian.Uint16(format)
	w.channels = int(binary.LittleEndian.Uint16(format[2:]))
	rate := binary.LittleEndian.Uint32(format[4:])
	switch rate {
	case rate44100, rate48000, rate96000:
		w.rate = int(rate)
	default:
		return w, fmt.Errorf("unsupported WAV sample rate %d", rate)
	}
	bits := binary.LittleEndian.Uint16(format[14:])
	supportedPCM := tag == wavPCM && (bits == pcm8Bits || bits == pcm16Bits || bits == pcm24Bits || bits == pcm32Bits)
	supportedFloat := tag == wavFloat && bits == floatBits
	if !supportedPCM && !supportedFloat {
		return w, fmt.Errorf("unsupported WAV encoding %d with %d bits", tag, bits)
	}
	w.floatingPoint = supportedFloat
	w.sampleBytes = int(bits) / bitsPerByte
	if w.channels != monoChannels && w.channels != stereoChannels {
		return w, fmt.Errorf("unsupported WAV channel count %d", w.channels)
	}
	frame := w.sampleBytes * w.channels
	if int(binary.LittleEndian.Uint16(format[12:])) != frame || len(w.data)%frame != 0 {
		return w, fmt.Errorf("incomplete or misaligned WAV frames")
	}
	return w, nil
}

func (w waveFile) sample(offset int) (float64, error) {
	data := w.data[offset:]
	switch w.sampleBytes {
	case pcm8Bits / bitsPerByte:
		const midpoint = 1 << (pcm8Bits - 1)
		return float64(int(data[0])-midpoint) / midpoint, nil
	case pcm16Bits / bitsPerByte:
		return float64(int16(binary.LittleEndian.Uint16(data))) / (1 << (pcm16Bits - 1)), nil
	case pcm24Bits / bitsPerByte:
		const shift = bitsPerByte
		v := uint32(data[0]) | uint32(data[1])<<bitsPerByte | uint32(data[2])<<pcm16Bits
		return float64(int32(v<<shift)>>shift) / (1 << (pcm24Bits - 1)), nil
	default:
		if !w.floatingPoint {
			return float64(int32(binary.LittleEndian.Uint32(data))) / (1 << (pcm32Bits - 1)), nil
		}
		v := float64(math.Float32frombits(binary.LittleEndian.Uint32(data)))
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("non-finite WAV sample at byte %d", offset)
		}
		return v, nil
	}
}

func (w waveFile) convert(channel int) ([]byte, error) {
	if channel < 0 || channel >= w.channels {
		return nil, fmt.Errorf("channel %d unavailable in %d-channel WAV", channel, w.channels)
	}
	stride := w.channels * w.sampleBytes
	frames := len(w.data) / stride
	start := 0
	for ; start < frames; start++ {
		v, err := w.sample(start * stride)
		if err != nil {
			return nil, err
		}
		if math.Abs(v) >= onsetThreshold {
			break
		}
	}
	if start == frames {
		return nil, fmt.Errorf("no WAV onset on the first channel")
	}
	count := min(frames-start, w.rate/impulseWindowsPerSecond)
	samples := make([]float64, count)
	for i := range samples {
		v, err := w.sample((start+i)*stride + channel*w.sampleBytes)
		if err != nil {
			return nil, err
		}
		samples[i] = v
	}
	return convertSamples(samples, w.rate, start)
}

func ConvertWAV(data []byte, channel int) ([]byte, error) {
	w, err := parseWAV(data)
	if err != nil {
		return nil, err
	}
	return w.convert(channel)
}
