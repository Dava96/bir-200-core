package pedal

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/Dava96/bir-200-core/ir"
)

const (
	irReadChunk   = 120
	irWriteChunk  = 240
	irPacketDelay = 8 * time.Millisecond
)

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
	r := irRecord{
		name: make([]byte, ImpulseResponse.NameSize),
		file: make([]byte, irFilenameRecordSize),
		coef: make([]byte, ImpulseResponse.WireCoefficientSize),
	}
	for _, section := range r.sections() {
		if err := s.readIRSection(ctx, slot, section); err != nil {
			return irRecord{}, err
		}
	}
	_, err := r.usedFilenameBytes()
	return r, err
}

func (s *Session) writeIR(ctx context.Context, slot int, record irRecord) error {
	filenameEnd, err := record.usedFilenameBytes()
	if err != nil {
		return err
	}
	for _, section := range record.sections() {
		if err := s.writeIRSection(ctx, slot, section); err != nil {
			return err
		}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(writeSettle):
	}
	record.file = record.file[:filenameEnd]
	for _, section := range record.sections() {
		if err := s.verifyIRSection(ctx, slot, section); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) writeIRSection(ctx context.Context, slot int, section irSection) error {
	for i := 0; i < len(section.data); i += irWriteChunk {
		end := min(i+irWriteChunk, len(section.data))
		a := irAddress(slot, section.offset+i)
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.out.Send(frame(setData, a, section.data[i:end])); err != nil {
			return fmt.Errorf("write IR slot %d at % X: %w", slot, a, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(irPacketDelay):
		}
	}
	return nil
}

func (s *Session) verifyIRSection(ctx context.Context, slot int, section irSection) error {
	for i := 0; i < len(section.data); i += irReadChunk {
		end := min(i+irReadChunk, len(section.data))
		a := irAddress(slot, section.offset+i)
		got, err := s.read(ctx, a, end-i)
		if err != nil {
			return fmt.Errorf("verify IR slot %d: %w", slot, err)
		}
		if !bytes.Equal(got, section.data[i:end]) {
			return fmt.Errorf("IR slot %d readback differs at % X", slot, a)
		}
	}
	return nil
}

func (s *Session) replaceIR(ctx context.Context, slot int, want irRecord) error {
	current := make([]byte, len(want.file))
	filename := irSection{offset: irFileOffset, data: current}
	if err := s.readIRSection(ctx, slot, filename); err != nil {
		return err
	}
	filenameEnd, err := want.usedFilenameBytes()
	if err != nil {
		return err
	}
	if !bytes.Equal(current[filenameEnd:], want.file[filenameEnd:]) {
		if err := s.writeIR(ctx, slot, want.withFullFilenameLength()); err != nil {
			return err
		}
	}
	if err := s.writeIR(ctx, slot, want); err != nil {
		return err
	}
	if err := s.readIRSection(ctx, slot, filename); err != nil {
		return err
	}
	if !bytes.Equal(current, want.file) {
		return fmt.Errorf("IR slot %d filename record differs after transfer", slot)
	}
	return nil
}
