package pedal

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/ir"
)

const (
	midiDigitBits       = 7
	irBase              = 0x68 << ((len(address{}) - 1) * midiDigitBits)
	irSlotStride        = 1 << 15
	irFileOffset        = ir.NameSize
	filenameLengthWidth = 4
	filenameLengthRadix = 16
	irCoefficientOffset = irFileOffset + filenameLengthWidth + ir.MaxFilenameBytes*hexbyte.PairWidth
	irReadChunk         = 120
	irWriteChunk        = 240
	irPacketDelay       = 8 * time.Millisecond
)

func irAddress(slot, offset int) address {
	n := irBase + (slot-1)*irSlotStride + offset
	var a address
	for i := len(a) - 1; i >= 0; i-- {
		a[i] = byte(n & midiMask)
		n >>= midiDigitBits
	}
	return a
}

func (s *Session) ImportWAV(ctx context.Context, slot int, filename string, data []byte, channel int) error {
	if err := validIRSlot(slot); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	w, err := ir.PrepareWAV(filename, data, channel)
	if err != nil {
		return err
	}
	coef, err := w.WireCoefficients()
	if err != nil {
		return err
	}
	name := bytes.Repeat([]byte{' '}, ir.NameSize)
	copy(name, w.Name)
	file := make([]byte, irCoefficientOffset-irFileOffset)
	file[filenameLengthWidth-2], file[filenameLengthWidth-1] = hexbyte.SplitNibbles(byte(len(w.Filename)))
	for i, v := range []byte(w.Filename) {
		pos := filenameLengthWidth + i*hexbyte.PairWidth
		file[pos], file[pos+1] = hexbyte.SplitNibbles(v)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop == nil {
		return fmt.Errorf("closed IR-200 session")
	}
	return s.writeIR(ctx, slot, irRecord{name, file, coef})
}

type irRecord struct{ name, file, coef []byte }

type irSection struct {
	offset int
	data   []byte
}

func (r irRecord) sections() []irSection {
	return []irSection{{0, r.name}, {irFileOffset, r.file}, {irCoefficientOffset, r.coef}}
}

func validIRSlot(n int) error {
	if n < 1 || n > ir.SlotCount {
		return fmt.Errorf("user IR slot %d outside 1..%d", n, ir.SlotCount)
	}
	return nil
}

func (r irRecord) filenameSize() (int, error) {
	length := 0
	for _, n := range r.file[:filenameLengthWidth] {
		if n >= filenameLengthRadix {
			return 0, fmt.Errorf("invalid IR filename length nibble %02x", n)
		}
		length = length*filenameLengthRadix + int(n)
	}
	if length > ir.MaxFilenameBytes {
		return 0, fmt.Errorf("invalid IR filename length %d", length)
	}
	return length, nil
}

func (s *Session) writeIR(ctx context.Context, slot int, r irRecord) error {
	size, err := r.filenameSize()
	if err != nil {
		return err
	}
	records := r.sections()
	for _, record := range records {
		for i := 0; i < len(record.data); i += irWriteChunk {
			end := min(i+irWriteChunk, len(record.data))
			a := irAddress(slot, record.offset+i)
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := s.out.Send(frame(setData, a, record.data[i:end])); err != nil {
				return fmt.Errorf("write IR slot %d at % X: %w", slot, a, err)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(irPacketDelay):
			}
		}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(writeSettle):
	}
	for _, record := range records {
		if record.offset == irFileOffset {
			record.data = record.data[:filenameLengthWidth+size*hexbyte.PairWidth]
		}
		for i := 0; i < len(record.data); i += irReadChunk {
			end := min(i+irReadChunk, len(record.data))
			a := irAddress(slot, record.offset+i)
			got, err := s.read(ctx, a, end-i)
			if err != nil {
				return fmt.Errorf("verify IR slot %d: %w", slot, err)
			}
			if !bytes.Equal(got, record.data[i:end]) {
				return fmt.Errorf("IR slot %d readback differs at % X", slot, a)
			}
		}
	}
	return nil
}
