package backup

import (
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func BenchmarkImportWAV(b *testing.B) {
	for _, rate := range []int{44100, 48000, 96000} {
		b.Run(fmt.Sprintf("%dHz", rate), func(b *testing.B) {
			const headerSize = 44
			frames := rate / 2
			wav := make([]byte, headerSize+frames*2)
			copy(wav, "RIFF")
			binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
			copy(wav[8:], "WAVEfmt ")
			binary.LittleEndian.PutUint32(wav[16:], 16)
			binary.LittleEndian.PutUint16(wav[20:], 1)
			binary.LittleEndian.PutUint16(wav[22:], 1)
			binary.LittleEndian.PutUint32(wav[24:], uint32(rate))
			binary.LittleEndian.PutUint32(wav[28:], uint32(rate*2))
			binary.LittleEndian.PutUint16(wav[32:], 2)
			binary.LittleEndian.PutUint16(wav[34:], 16)
			copy(wav[36:], "data")
			binary.LittleEndian.PutUint32(wav[40:], uint32(frames*2))
			for i := range frames {
				t := float64(i) / float64(rate)
				sample := 16000 * math.Exp(-12*t) * math.Cos(2*math.Pi*251*t)
				binary.LittleEndian.PutUint16(wav[headerSize+i*2:], uint16(int16(sample)))
			}
			var f File
			b.ReportAllocs()
			for b.Loop() {
				if err := f.ImportWAV(1, "bench.wav", wav, 0); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
