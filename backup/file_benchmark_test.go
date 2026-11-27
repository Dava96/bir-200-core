package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkALB(b *testing.B) {
	path := os.Getenv("BIR_ALB_BENCH_FILE")
	if path == "" {
		b.Skip("set BIR_ALB_BENCH_FILE to an IR-200 backup")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	file, err := Decode(data)
	if err != nil {
		b.Fatal(err)
	}
	const memory = 1

	b.Run("Decode", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for b.Loop() {
			if _, err := Decode(data); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Open", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for b.Loop() {
			contents, err := os.ReadFile(path)
			if err != nil {
				b.Fatal(err)
			}
			if _, err := Decode(contents); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("ListNames", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			for i := range file.UserPatch {
				patch, err := file.Patch(i + 1)
				if err != nil {
					b.Fatal(err)
				}
				if _, err := patch.Name(); err != nil {
					b.Fatal(err)
				}
			}
		}
	})

	b.Run("EditPatch", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			if err := editBenchmarkPatch(file, memory); err != nil {
				b.Fatal(err)
			}
		}
	})

	b.Run("Encode", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(data)))
		for b.Loop() {
			if _, err := file.Encode(); err != nil {
				b.Fatal(err)
			}
		}
	})

	for _, name := range []string{"Save", "SaveWithRecovery"} {
		b.Run(name, func(b *testing.B) {
			dir := b.TempDir()
			target := filepath.Join(dir, "edit.alb")
			const mode = 0600
			if err := os.WriteFile(target, data, mode); err != nil {
				b.Fatal(err)
			}
			expected := data
			var recovery *RecoveryCopy
			if name == "SaveWithRecovery" {
				recovery = &RecoveryCopy{Directory: dir, Pattern: "recovery-*.alb"}
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := editBenchmarkPatch(file, memory); err != nil {
					b.Fatal(err)
				}
				result, err := file.ReplaceFile(target, expected, recovery)
				if err != nil {
					b.Fatal(err)
				}
				expected = result.Contents
			}
		})
	}
}

func editBenchmarkPatch(file *File, memory int) error {
	patch, err := file.Patch(memory)
	if err != nil {
		return err
	}
	if err := patch.SetName("Benchmark"); err != nil {
		return err
	}
	return file.SetPatch(memory, patch)
}
