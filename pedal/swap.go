package pedal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/ir"
)

const irRecoveryTimeout = time.Minute

func (s *Session) readIRSection(ctx context.Context, slot int, section irSection) error {
	for i := 0; i < len(section.data); i += irReadChunk {
		end := min(i+irReadChunk, len(section.data))
		data, err := s.read(ctx, irAddress(slot, section.offset+i), end-i)
		if err != nil {
			return fmt.Errorf("read IR slot %d: %w", slot, err)
		}
		copy(section.data[i:end], data)
	}
	return nil
}

func (s *Session) readIR(ctx context.Context, slot int) (irRecord, error) {
	r := irRecord{make([]byte, ir.NameSize), make([]byte, irCoefficientOffset-irFileOffset), make([]byte, ir.WireCoefficientSize)}
	for _, section := range r.sections() {
		if err := s.readIRSection(ctx, slot, section); err != nil {
			return irRecord{}, err
		}
	}
	_, err := r.filenameSize()
	return r, err
}

func (s *Session) replaceIR(ctx context.Context, slot int, want irRecord) error {
	current := make([]byte, len(want.file))
	if err := s.readIRSection(ctx, slot, irSection{irFileOffset, current}); err != nil {
		return err
	}
	size, err := want.filenameSize()
	if err != nil {
		return err
	}
	end := filenameLengthWidth + hexbyte.PairWidth*size
	if !bytes.Equal(current[end:], want.file[end:]) {
		full := want
		full.file = bytes.Clone(want.file)
		full.file[filenameLengthWidth-2], full.file[filenameLengthWidth-1] = hexbyte.SplitNibbles(ir.MaxFilenameBytes)
		if err := s.writeIR(ctx, slot, full); err != nil {
			return err
		}
	}
	if err := s.writeIR(ctx, slot, want); err != nil {
		return err
	}
	if err := s.readIRSection(ctx, slot, irSection{irFileOffset, current}); err != nil {
		return err
	}
	if !bytes.Equal(current, want.file) {
		return fmt.Errorf("IR slot %d filename record differs after transfer", slot)
	}
	return nil
}

type savedIR struct {
	slot   int
	record irRecord
}

type IRSwapRecoveryError struct {
	cause    error
	original []savedIR
}

func (e *IRSwapRecoveryError) Error() string {
	return fmt.Sprintf("IR swap recovery incomplete: %v", e.cause)
}
func (e *IRSwapRecoveryError) Unwrap() error { return e.cause }

func (e *IRSwapRecoveryError) Restore(ctx context.Context, s *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restoreIRSlots(ctx, e.original)
}

func (s *Session) restoreIRSlots(ctx context.Context, original []savedIR) error {
	var result error
	for _, v := range original {
		result = errors.Join(result, s.replaceIR(ctx, v.slot, v.record))
	}
	return result
}

func (s *Session) SwapIRSlots(ctx context.Context, first, second int) error {
	for _, n := range []int{first, second} {
		if err := validIRSlot(n); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if first == second {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.readIR(ctx, first)
	if err != nil {
		return err
	}
	b, err := s.readIR(ctx, second)
	if err != nil {
		return err
	}
	if bytes.Equal(a.file, b.file) && bytes.Equal(a.name, b.name) && bytes.Equal(a.coef, b.coef) {
		return nil
	}
	original := []savedIR{{first, a}, {second, b}}
	for i, record := range []irRecord{b, a} {
		if err = s.replaceIR(ctx, original[i].slot, record); err != nil {
			touched := original[:i+1]
			recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), irRecoveryTimeout)
			defer cancel()
			if restoreErr := s.restoreIRSlots(recovery, touched); restoreErr != nil {
				return &IRSwapRecoveryError{errors.Join(err, restoreErr), touched}
			}
			return fmt.Errorf("IR swap failed; originals restored: %w", err)
		}
	}
	return nil
}
