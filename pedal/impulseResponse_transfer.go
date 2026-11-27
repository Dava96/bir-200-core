package pedal

import (
	"bytes"
	"context"
	"fmt"
	"time"

	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
)

const (
	impulseResponseReadChunk   = 120
	impulseResponseWriteChunk  = 240
	impulseResponsePacketDelay = 8 * time.Millisecond
)

func (s *Session) readImpulseResponseSection(ctx context.Context, slot int, section impulseResponseSection) error {
	for i := 0; i < len(section.data); i += impulseResponseReadChunk {
		end := min(i+impulseResponseReadChunk, len(section.data))
		data, err := s.read(ctx, impulseResponseAddress(slot, section.offset+i), end-i)
		if err != nil {
			return fmt.Errorf("read IR slot %d: %w", slot, err)
		}
		copy(section.data[i:end], data)
	}
	return nil
}

func (s *Session) readImpulseResponse(ctx context.Context, slot int) (impulseResponseRecord, error) {
	r := impulseResponseRecord{
		name: make([]byte, ImpulseResponse.NameSize),
		file: make([]byte, impulseResponseFilenameRecordSize),
		coef: make([]byte, ImpulseResponse.WireCoefficientSize),
	}
	for _, section := range r.sections() {
		if err := s.readImpulseResponseSection(ctx, slot, section); err != nil {
			return impulseResponseRecord{}, err
		}
	}
	_, err := r.usedFilenameBytes()
	return r, err
}

func (s *Session) writeImpulseResponse(ctx context.Context, slot int, record impulseResponseRecord) error {
	filenameEnd, err := record.usedFilenameBytes()
	if err != nil {
		return err
	}
	for _, section := range record.sections() {
		if err := s.writeImpulseResponseSection(ctx, slot, section); err != nil {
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
		if err := s.verifyImpulseResponseSection(ctx, slot, section); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) writeImpulseResponseSection(ctx context.Context, slot int, section impulseResponseSection) error {
	for i := 0; i < len(section.data); i += impulseResponseWriteChunk {
		end := min(i+impulseResponseWriteChunk, len(section.data))
		a := impulseResponseAddress(slot, section.offset+i)
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.out.Send(frame(setData, a, section.data[i:end])); err != nil {
			return fmt.Errorf("write IR slot %d at % X: %w", slot, a, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(impulseResponsePacketDelay):
		}
	}
	return nil
}

func (s *Session) verifyImpulseResponseSection(ctx context.Context, slot int, section impulseResponseSection) error {
	for i := 0; i < len(section.data); i += impulseResponseReadChunk {
		end := min(i+impulseResponseReadChunk, len(section.data))
		a := impulseResponseAddress(slot, section.offset+i)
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

func (s *Session) replaceImpulseResponse(ctx context.Context, slot int, want impulseResponseRecord) error {
	current := make([]byte, len(want.file))
	filename := impulseResponseSection{offset: impulseResponseFileOffset, data: current}
	if err := s.readImpulseResponseSection(ctx, slot, filename); err != nil {
		return err
	}
	filenameEnd, err := want.usedFilenameBytes()
	if err != nil {
		return err
	}
	if !bytes.Equal(current[filenameEnd:], want.file[filenameEnd:]) {
		if err := s.writeImpulseResponse(ctx, slot, want.withFullFilenameLength()); err != nil {
			return err
		}
	}
	if err := s.writeImpulseResponse(ctx, slot, want); err != nil {
		return err
	}
	if err := s.readImpulseResponseSection(ctx, slot, filename); err != nil {
		return err
	}
	if !bytes.Equal(current, want.file) {
		return fmt.Errorf("IR slot %d filename record differs after transfer", slot)
	}
	return nil
}
