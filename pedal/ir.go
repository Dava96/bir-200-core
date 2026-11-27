package pedal

import (
	"bytes"
	"context"
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/ir"
)

const (
	midiDigitBits        = 7
	irBase               = 0x68 << ((len(address{}) - 1) * midiDigitBits)
	irSlotStride         = 1 << 15
	irFileOffset         = ImpulseResponse.NameSize
	filenameLengthWidth  = 4
	filenameLengthRadix  = 16
	irFilenameRecordSize = filenameLengthWidth + ImpulseResponse.MaxFilenameBytes*hexbyte.PairWidth
	irCoefficientOffset  = irFileOffset + irFilenameRecordSize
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
	w, err := ImpulseResponse.PrepareWAV(filename, data, channel)
	if err != nil {
		return err
	}
	record, err := wavIRRecord(w)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop == nil {
		return fmt.Errorf("closed IR-200 session")
	}
	return s.writeIR(ctx, slot, record)
}

func wavIRRecord(w *ImpulseResponse.WAVImport) (irRecord, error) {
	coefficients, err := w.WireCoefficients()
	if err != nil {
		return irRecord{}, err
	}
	name := bytes.Repeat([]byte{' '}, ImpulseResponse.NameSize)
	copy(name, w.Name)
	filename := make([]byte, irFilenameRecordSize)
	setIRFilenameLength(filename, len(w.Filename))
	for i := range len(w.Filename) {
		pos := filenameLengthWidth + i*hexbyte.PairWidth
		filename[pos], filename[pos+1] = hexbyte.SplitNibbles(w.Filename[i])
	}
	return irRecord{name: name, file: filename, coef: coefficients}, nil
}

func setIRFilenameLength(record []byte, length int) {
	digits := record[:filenameLengthWidth]
	for i := len(digits) - 1; i >= 0; i-- {
		digits[i] = byte(length % filenameLengthRadix)
		length /= filenameLengthRadix
	}
}

type irRecord struct{ name, file, coef []byte }

type irSection struct {
	offset int
	data   []byte
}

func (r irRecord) sections() [3]irSection {
	return [...]irSection{{0, r.name}, {irFileOffset, r.file}, {irCoefficientOffset, r.coef}}
}

func (r irRecord) equal(other irRecord) bool {
	return bytes.Equal(r.name, other.name) && bytes.Equal(r.file, other.file) && bytes.Equal(r.coef, other.coef)
}

func validIRSlot(n int) error {
	if n < 1 || n > ImpulseResponse.SlotCount {
		return fmt.Errorf("user IR slot %d outside 1..%d", n, ImpulseResponse.SlotCount)
	}
	return nil
}

func (r irRecord) usedFilenameBytes() (int, error) {
	length := 0
	for _, n := range r.file[:filenameLengthWidth] {
		if n >= filenameLengthRadix {
			return 0, fmt.Errorf("invalid IR filename length nibble %02x", n)
		}
		length = length*filenameLengthRadix + int(n)
	}
	if length > ImpulseResponse.MaxFilenameBytes {
		return 0, fmt.Errorf("invalid IR filename length %d", length)
	}
	return filenameLengthWidth + length*hexbyte.PairWidth, nil
}

func (r irRecord) withFullFilenameLength() irRecord {
	r.file = bytes.Clone(r.file)
	setIRFilenameLength(r.file, ImpulseResponse.MaxFilenameBytes)
	return r
}
