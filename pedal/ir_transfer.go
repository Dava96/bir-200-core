package pedal

import (
	"bytes"
	"context"
	"fmt"
	"time"

	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
)

const (
	impulseResponseReadChunk   = 240
	impulseResponseReadWindow  = 8
	impulseResponseWriteChunk  = 240
	impulseResponsePacketDelay = 8 * time.Millisecond
)

func (s *Session) readImpulseResponseSection(ctx context.Context, slot int, section impulseResponseSection) error {
	window := impulseResponseReadChunk
	if section.offset == impulseResponseCoefficientOffset {
		window *= impulseResponseReadWindow
	}
	for offset := 0; offset < len(section.data); offset += window {
		batch := section.data[offset:min(offset+window, len(section.data))]
		if err := s.readImpulseResponseBatch(ctx, slot, section.offset+offset, batch); err != nil {
			return fmt.Errorf("read IR slot %d: %w", slot, err)
		}
	}
	return nil
}

func (s *Session) readImpulseResponseBatch(ctx context.Context, slot, offset int, data []byte) error {
	var requests [impulseResponseReadWindow]readRequest
	count := 0
	for pos := 0; pos < len(data); pos += impulseResponseReadChunk {
		requests[count] = readRequest{impulseResponseAddress(slot, offset+pos), data[pos:min(pos+impulseResponseReadChunk, len(data))]}
		count++
	}
	return s.readBatch(ctx, requests[:count])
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
	got := make([]byte, len(section.data))
	if err := s.readImpulseResponseSection(ctx, slot, impulseResponseSection{section.offset, got}); err != nil {
		return fmt.Errorf("verify IR slot %d: %w", slot, err)
	}
	if !bytes.Equal(got, section.data) {
		return fmt.Errorf("IR slot %d readback differs at section % X", slot, impulseResponseAddress(slot, section.offset))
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
