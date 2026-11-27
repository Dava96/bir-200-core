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

// ReadLive returns the selected memory number and the current edit buffer,
// including unsaved edits. It checks that the same memory is selected at both
// ends of the read.
func (s *Session) ReadLive(ctx context.Context) (int, *bank.Patch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, err := s.selection(ctx)
	if err != nil {
		return 0, nil, err
	}
	data, err := s.snapshot(ctx, editBuffer)
	if err != nil {
		return 0, nil, err
	}
	if err = s.checkSelection(ctx, n); err != nil {
		return 0, nil, err
	}
	p, err := data.decode()
	return n, p, err
}

// ReadMemory reads a stored memory from 1 to 128 without selecting it or reading
// its temporary edit buffer.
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

// EditLive applies edit to the pedal's current patch without saving it to a
// stored memory. The pedal must have expectedMemory selected when the edit
// begins and when each changed block is written.
//
// If edit returns an error, EditLive returns that error before writing anything
// to the pedal. The callback runs with the session locked and must not call
// methods on the same session.
//
// EditLive reads back each block it writes. An error after writes begin can
// leave the edit buffer partially updated. Call [Session.ReadLive] before
// retrying an edit that depends on the current values.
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

// SaveToMemory writes the patch's supported settings to memory 1 through 128.
// It writes only the blocks that differ and verifies the stored settings by
// reading them back. Cabinet selections continue to refer to IRs on the pedal.
//
// An error after writes begin can leave the memory partially updated. Retrying
// with the same patch reads the destination again before writing the remaining
// differences.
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
