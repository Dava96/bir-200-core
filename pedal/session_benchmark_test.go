package pedal

import (
	"bytes"
	"context"
	"testing"

	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/ir"
)

func BenchmarkMIDI(b *testing.B) {
	ctx := context.Background()
	b.Run("ReadMemory", func(b *testing.B) {
		s, out := setup(b)
		b.ReportAllocs()
		for b.Loop() {
			if _, err := s.ReadMemory(ctx, firstMemory); err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(out.reads)/float64(b.N), "requests/op")
	})
	b.Run("ReadLive", func(b *testing.B) {
		s, out := setup(b)
		b.ReportAllocs()
		for b.Loop() {
			if _, _, err := s.ReadLive(ctx); err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(out.reads)/float64(b.N), "requests/op")
	})
	b.Run("EditLive", func(b *testing.B) {
		s, out := setup(b)
		name := "First"
		edit := func(p *bank.Patch) error { return p.SetName(name) }
		b.ReportAllocs()
		for b.Loop() {
			if name == "First" {
				name = "Second"
			} else {
				name = "First"
			}
			if err := s.EditLive(ctx, firstMemory, edit); err != nil {
				b.Fatal(err)
			}
		}
		b.ReportMetric(float64(out.reads)/float64(b.N), "requests/op")
	})
	for _, name := range []string{"ReadBackupEmptyIRs", "ReadBackupFullIRs"} {
		b.Run(name, func(b *testing.B) {
			s, out := setup(b)
			if name == "ReadBackupFullIRs" {
				filename := make([]byte, impulseResponseReadChunk)
				setImpulseResponseFilenameLength(filename, len("a"))
				filename[filenameLengthWidth], filename[filenameLengthWidth+1] = 6, 1
				displayName := bytes.Repeat([]byte{' '}, ir.NameSize)
				for slot := 1; slot <= ir.SlotCount; slot++ {
					out.data[impulseResponseAddress(slot, impulseResponseFileOffset)] = filename
					out.data[impulseResponseAddress(slot, 0)] = displayName
				}
			}
			b.ReportAllocs()
			for b.Loop() {
				if _, err := s.ReadBackup(ctx); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(out.reads)/float64(b.N), "requests/op")
		})
	}
}
