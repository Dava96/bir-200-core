package pedal

import (
	"bytes"
	"context"
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
)

const (
	midiDigitBits                     = 7
	impulseResponseBase               = 0x68 << ((len(address{}) - 1) * midiDigitBits)
	impulseResponseSlotStride         = 1 << 15
	impulseResponseFileOffset         = ImpulseResponse.NameSize
	filenameLengthWidth               = 4
	filenameLengthRadix               = 16
	impulseResponseFilenameRecordSize = filenameLengthWidth + ImpulseResponse.MaxFilenameBytes*hexbyte.PairWidth
	impulseResponseCoefficientOffset  = impulseResponseFileOffset + impulseResponseFilenameRecordSize
)

func impulseResponseAddress(slot, offset int) address {
	return midiAddress(impulseResponseBase + (slot-1)*impulseResponseSlotStride + offset)
}

// ImportWAV converts a channel and replaces a physical user IR slot from 1 to 128.
// Channel 0 selects mono or stereo left, and channel 1 selects stereo right.
// The transfer verifies the written data. A transfer error can leave a partial
// replacement, so retry the full import before relying on that slot.
func (s *Session) ImportWAV(ctx context.Context, slot int, filename string, data []byte, channel int) error {
	if err := validImpulseResponseSlot(slot); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	w, err := ImpulseResponse.PrepareWAV(filename, data, channel)
	if err != nil {
		return err
	}
	record, err := wavImpulseResponseRecord(w)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop == nil {
		return fmt.Errorf("closed IR-200 session")
	}
	return s.writeImpulseResponse(ctx, slot, record)
}

func wavImpulseResponseRecord(w *ImpulseResponse.WAVImport) (impulseResponseRecord, error) {
	coefficients, err := w.WireCoefficients()
	if err != nil {
		return impulseResponseRecord{}, err
	}
	name := bytes.Repeat([]byte{' '}, ImpulseResponse.NameSize)
	copy(name, w.Name)
	filename := make([]byte, impulseResponseFilenameRecordSize)
	setImpulseResponseFilenameLength(filename, len(w.Filename))
	for i := range len(w.Filename) {
		pos := filenameLengthWidth + i*hexbyte.PairWidth
		filename[pos], filename[pos+1] = hexbyte.SplitNibbles(w.Filename[i])
	}
	return impulseResponseRecord{name: name, file: filename, coef: coefficients}, nil
}

func setImpulseResponseFilenameLength(record []byte, length int) {
	digits := record[:filenameLengthWidth]
	for i := len(digits) - 1; i >= 0; i-- {
		digits[i] = byte(length % filenameLengthRadix)
		length /= filenameLengthRadix
	}
}

type impulseResponseRecord struct{ name, file, coef []byte }

type impulseResponseSection struct {
	offset int
	data   []byte
}

func (r impulseResponseRecord) sections() [3]impulseResponseSection {
	return [...]impulseResponseSection{{0, r.name}, {impulseResponseFileOffset, r.file}, {impulseResponseCoefficientOffset, r.coef}}
}

func (r impulseResponseRecord) equal(other impulseResponseRecord) bool {
	return bytes.Equal(r.name, other.name) && bytes.Equal(r.file, other.file) && bytes.Equal(r.coef, other.coef)
}

func validImpulseResponseSlot(n int) error {
	if n < 1 || n > ImpulseResponse.SlotCount {
		return fmt.Errorf("user IR slot %d outside 1..%d", n, ImpulseResponse.SlotCount)
	}
	return nil
}

func (r impulseResponseRecord) usedFilenameBytes() (int, error) {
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

func (r impulseResponseRecord) withFullFilenameLength() impulseResponseRecord {
	r.file = bytes.Clone(r.file)
	setImpulseResponseFilenameLength(r.file, ImpulseResponse.MaxFilenameBytes)
	return r
}
