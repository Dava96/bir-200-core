package pedal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Dava96/bir-200-core/backup"
)

// RestoreBackup writes and verifies a complete revision 0000 IR-200 backup.
// It checks the backup layout and requires a matching USB mode before writing
// to the pedal. Empty slots in the backup clear occupied slots on the device.
//
// An interruption can leave the pedal partly restored. Reconnect if necessary
// and retry with the same backup and a fresh context. The retry compares the
// backup with the device and writes the remaining differences.
func (s *Session) RestoreBackup(ctx context.Context, f *backup.File) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	img, err := prepareRestore(f)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkRestoreUSBMode(ctx, img); err != nil {
		return err
	}
	if err := s.syncRestoreImage(ctx, img, true); err != nil {
		return fmt.Errorf("restore: %w", err)
	}
	if err := s.syncRestoreImage(ctx, img, false); err != nil {
		return fmt.Errorf("final verification: %w", err)
	}
	return nil
}

func (s *Session) checkRestoreUSBMode(ctx context.Context, img *restoreImage) error {
	for _, block := range img.blocks {
		if block.name != "SYSTEM%USB" {
			continue
		}
		data, err := s.read(ctx, block.addr, len(block.data))
		if err != nil {
			return err
		}
		if data[0] != block.data[0] {
			return fmt.Errorf("USB mode differs: disconnect USB and select the backup's mode on the pedal before restoring")
		}
		return nil
	}
	return fmt.Errorf("missing USB settings")
}

func (s *Session) syncRestoreImage(ctx context.Context, img *restoreImage, writeChanges bool) error {
	for i, want := range img.slots {
		if err := s.syncRestoreSlot(ctx, i+1, want, writeChanges); err != nil {
			return fmt.Errorf("IR slot %d: %w", i+1, err)
		}
	}
	for _, block := range img.blocks {
		if err := s.syncRestoreBlock(ctx, block, writeChanges); err != nil {
			return fmt.Errorf("%s: %w", block.name, err)
		}
	}
	return nil
}

func (s *Session) syncRestoreSlot(ctx context.Context, slot int, want impulseResponseRecord, writeChanges bool) error {
	filename := make([]byte, impulseResponseFilenameRecordSize)
	if err := s.readImpulseResponseSection(ctx, slot, impulseResponseSection{impulseResponseFileOffset, filename}); err != nil {
		return err
	}
	if want.file == nil {
		var emptyLength [filenameLengthWidth]byte
		if bytes.Equal(filename[:filenameLengthWidth], emptyLength[:]) {
			return nil
		}
		if !writeChanges {
			return fmt.Errorf("expected an empty slot")
		}
		return s.clearRestoreSlot(ctx, slot)
	}
	if bytes.Equal(filename, want.file) {
		got := impulseResponseRecord{file: filename}
		if err := s.readSlotNameAndCoefficients(ctx, slot, &got); err != nil {
			return err
		}
		if got.equal(want) {
			return nil
		}
	}
	if !writeChanges {
		return fmt.Errorf("slot contents differ from backup")
	}
	return s.replaceImpulseResponse(ctx, slot, want)
}

func (s *Session) syncRestoreBlock(ctx context.Context, block restoreBlock, writeChanges bool) error {
	for pos := 0; pos < len(block.data); pos += impulseResponseWriteChunk {
		chunk := block.data[pos:min(pos+impulseResponseWriteChunk, len(block.data))]
		addr := midiAddress(block.addr.linearOffset() + pos)
		got, err := s.read(ctx, addr, len(chunk))
		if err != nil {
			return err
		}
		if bytes.Equal(got, chunk) {
			continue
		}
		if !writeChanges {
			return fmt.Errorf("readback differs at % X", addr)
		}
		if err := s.write(ctx, addr, chunk); err != nil {
			return err
		}
	}
	return nil
}

var editorModeAddress = address{0x7f, 0, 0, 1}

func (s *Session) clearRestoreSlot(ctx context.Context, slot int) (err error) {
	mode, err := s.read(ctx, editorModeAddress, 1)
	if err != nil {
		return err
	}
	switch mode[0] {
	case 0:
		defer func() {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), replyTimeout+writeSettle)
			defer cancel()
			if resetErr := s.write(cleanup, editorModeAddress, mode); resetErr != nil {
				err = errors.Join(err, fmt.Errorf("restore editor communication mode: %w", resetErr))
			}
		}()
		if err := s.write(ctx, editorModeAddress, []byte{1}); err != nil {
			return err
		}
	case 1:
	default:
		return fmt.Errorf("unsupported editor communication mode %d", mode[0])
	}
	return s.sendSlotClear(ctx, slot)
}

func (s *Session) sendSlotClear(ctx context.Context, slot int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	const clearSlotCommand = 0x7f
	const irClearGroup = 0x02
	if err := s.out.Send(frame(setData, address{clearSlotCommand, 0, irClearGroup, 0}, []byte{0, byte(slot - 1)})); err != nil {
		return err
	}
	wait, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	ticker := time.NewTicker(writeSettle)
	defer ticker.Stop()
	for {
		select {
		case <-wait.Done():
			return fmt.Errorf("waiting for slot to clear: %w", wait.Err())
		case <-ticker.C:
			length, err := s.read(wait, impulseResponseAddress(slot, impulseResponseFileOffset), filenameLengthWidth)
			if err != nil {
				return err
			}
			if [filenameLengthWidth]byte(length) == ([filenameLengthWidth]byte{}) {
				return nil
			}
		}
	}
}
