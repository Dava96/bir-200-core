package pedal

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/bank"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/externalctl"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/onboardfootswitch"
	"github.com/Dava96/bir-200-core/sendreturn"
)

const (
	firstMemory   = 1
	lastMemory    = 128
	editBuffer    = 0
	patchBase     = 0x20
	pageStep      = 0x10
	pagesPerBank  = 8
	selectionSize = 2
)

var blocks = [...]struct {
	key  string
	size int
}{
	{bank.NameKey, bank.NameSize}, {amp.Key, amp.BlockSize}, {noisesuppressor.Key, noisesuppressor.BlockSize},
	{sendreturn.Key, sendreturn.BlockSize}, {cabinet.Key, cabinet.BlockSize}, {cabinet.KeyA, cabinet.ChannelSize},
	{cabinet.KeyB, cabinet.ChannelSize}, {ambience.Key, ambience.BlockSize}, {eq.PatchKey, 1}, {eq.PatchKeyA, eq.ChannelSize},
	{eq.PatchKeyB, eq.ChannelSize}, {bank.InputKey, 1}, {onboardfootswitch.DownKey, assignment.BlockSize},
	{onboardfootswitch.UpKey, assignment.BlockSize}, {externalctl.CTL1Key, assignment.BlockSize},
	{externalctl.CTL2Key, assignment.BlockSize}, {expression.Key, expression.BlockSize},
}

func patchAddress(memory, index int) address {
	return address{byte(patchBase + memory/pagesPerBank), byte(memory%pagesPerBank*pageStep + index/pagesPerBank), byte(index % pagesPerBank * pageStep), 0}
}

type snapshot [len(blocks)][]byte

func (s *Session) selection(ctx context.Context) (int, error) {
	data, err := s.read(ctx, address{}, selectionSize)
	if err != nil {
		return 0, err
	}
	n, err := hexbyte.JoinNibbles(data[0], data[1])
	if err != nil || n >= lastMemory {
		return 0, fmt.Errorf("invalid selected memory % X", data)
	}
	return int(n) + firstMemory, nil
}

func checkMemory(n int) error {
	if n < firstMemory || n > lastMemory {
		return fmt.Errorf("memory %d outside 1..128", n)
	}
	return nil
}

func (s *Session) checkSelection(ctx context.Context, expected int) error {
	got, err := s.selection(ctx)
	if err != nil {
		return err
	}
	if got != expected {
		return fmt.Errorf("selected memory changed from %d to %d", expected, got)
	}
	return nil
}

func (s *Session) snapshot(ctx context.Context, memory int) (snapshot, error) {
	var result snapshot
	for i, b := range blocks {
		data, err := s.read(ctx, patchAddress(memory, i), b.size)
		if err != nil {
			return snapshot{}, fmt.Errorf("read %s: %w", b.key, err)
		}
		result[i] = data
	}
	return result, nil
}

func (data snapshot) decode() (*bank.Patch, error) {
	return bank.DecodePatch(data.encodedBlocks())
}

func (data snapshot) encodedBlocks() bank.EncodedBlocks {
	record := make(bank.EncodedBlocks, len(blocks))
	for i, b := range blocks {
		fields := make([]string, b.size)
		hexbyte.Write(fields, data[i])
		record[b.key] = fields
	}
	return record
}

func encode(p *bank.Patch) (snapshot, error) {
	var values snapshot
	if p == nil {
		return values, errors.New("missing patch")
	}
	record, err := p.Encode()
	if err != nil {
		return values, err
	}
	for i, b := range blocks {
		raw := make([]byte, b.size)
		if err := hexbyte.Read(b.key, record[b.key], raw); err != nil {
			return values, err
		}
		for _, v := range raw {
			if v > midiMask {
				return values, fmt.Errorf("%s contains non-MIDI byte %02x", b.key, v)
			}
		}
		values[i] = raw
	}
	return values, nil
}

// ReadLive returns the selected memory number (1 through 128) and a snapshot
// of its edit buffer, including unsaved edits. Editing the returned patch
// does not change the pedal. Use [Session.EditLive] to apply live changes.
// ReadLive returns an error if the selected memory differs between the start
// and end of the read.
func (s *Session) ReadLive(ctx context.Context) (int, *bank.Patch, error) {
	n, data, err := s.readLiveSnapshot(ctx)
	if err != nil {
		return 0, nil, err
	}
	p, err := data.decode()
	return n, p, err
}

func (s *Session) readLiveSnapshot(ctx context.Context) (int, snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, err := s.selection(ctx)
	if err != nil {
		return 0, snapshot{}, err
	}
	data, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		return 0, snapshot{}, err
	}
	if err = s.checkSelection(ctx, n); err != nil {
		return 0, snapshot{}, err
	}
	return n, data, nil
}

// ReadMemory reads the stored patch at memory, from 1 to 128, without
// recalling it. Use [Session.ReadLive] for unsaved edits to the current patch.
func (s *Session) ReadMemory(ctx context.Context, memory int) (*bank.Patch, error) {
	if err := checkMemory(memory); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := s.snapshot(ctx, memory)
	if err != nil {
		return nil, err
	}
	return data.decode()
}

// EditLive applies edit to the current patch without saving it to pedal memory.
// Keep expectedMemory selected throughout the edit. If edit returns an error,
// the method returns that error before writing to the pedal. The callback runs
// with the session locked and must not call methods on the same session.
//
// Once writes begin, an error or cancellation can leave part of the edit
// applied. Use [Session.ReadLive] to confirm the selected memory and inspect its
// values before retrying, using a fresh context if ctx was canceled. If you
// were raising gain from 30 to 31, retry with 31 as the target. Adding one to
// the value read back could apply the same change twice.
func (s *Session) EditLive(ctx context.Context, expectedMemory int, edit func(*bank.Patch) error) error {
	if err := checkMemory(expectedMemory); err != nil {
		return err
	}
	if edit == nil {
		return errors.New("missing patch edit")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkSelection(ctx, expectedMemory); err != nil {
		return err
	}
	before, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		return err
	}
	p, err := before.decode()
	if err != nil {
		return err
	}
	if err = edit(p); err != nil {
		return err
	}
	after, err := encode(p)
	if err != nil {
		return err
	}
	return s.apply(ctx, editBuffer, expectedMemory, before, after)
}

// SaveToMemory writes the patch's supported settings to memory 1 through 128
// and reads back each block it writes. The live edit buffer is left in place.
// To save the current edit buffer, get the patch with [Session.ReadLive] and
// pass it to SaveToMemory. Cabinet selections refer to IRs already on the pedal.
//
// If the write is interrupted, some settings may already be saved. Retry with
// the same destination and patch. SaveToMemory reads the memory again and
// writes only the blocks that still differ.
func (s *Session) SaveToMemory(ctx context.Context, memory int, p *bank.Patch) error {
	if err := checkMemory(memory); err != nil {
		return err
	}
	want, err := encode(p)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before, err := s.snapshot(ctx, memory)
	if err != nil {
		return err
	}
	return s.apply(ctx, memory, 0, before, want)
}

func (s *Session) apply(ctx context.Context, memory, expectedSelection int, before, after snapshot) error {
	for i, b := range blocks {
		if bytes.Equal(before[i], after[i]) {
			continue
		}
		addr := patchAddress(memory, i)
		now, err := s.read(ctx, addr, b.size)
		if err != nil {
			return err
		}
		if !bytes.Equal(now, before[i]) {
			return fmt.Errorf("%s changed on pedal during edit", b.key)
		}
		if memory == editBuffer {
			if err := s.checkSelection(ctx, expectedSelection); err != nil {
				return err
			}
		}
		if err = s.write(ctx, addr, after[i]); err != nil {
			return fmt.Errorf("write %s: %w", b.key, err)
		}
	}
	if memory == editBuffer {
		return s.checkSelection(ctx, expectedSelection)
	}
	actual, err := s.snapshot(ctx, memory)
	if err != nil {
		return err
	}
	for i, b := range blocks {
		if !bytes.Equal(actual[i], after[i]) {
			return fmt.Errorf("save verification failed for %s", b.key)
		}
	}
	return nil
}
