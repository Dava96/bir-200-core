// Package pedal reads and writes an IR-200 over USB MIDI.
//
// Use [Connect] with a MIDI driver or [Open] with a dedicated pair of ports.
// Close the session before closing the driver. [Session.EditLive] changes the
// current edit buffer, [Session.SaveToMemory] writes a stored patch, and
// [Session.RestoreBackup] writes a complete backup.
package pedal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"gitlab.com/gomidi/midi/v2/drivers"
)

const (
	requestData    = 0x11
	setData        = 0x12
	endSysEx       = 0xf7
	midiMask       = 0x7f
	replyQueueSize = 32
	replyTimeout   = time.Second
	writeSettle    = 85 * time.Millisecond
)

var header = []byte{0xf0, 0x41, 0x10, 0, 0, 0, 0, 6}

// A Session owns the two open MIDI ports and serializes requests to one pedal.
// The front panel can still change the pedal during a request. Obtain a session
// with [Connect] or [Open].
type Session struct {
	mu      sync.Mutex
	in      drivers.In
	out     drivers.Out
	stop    func()
	replies chan []byte
	fault   chan error
}

// Open starts a session on explicitly selected IR-200 music ports. It opens both
// ports and listens for replies on the input. The session takes ownership of the
// ports on success.
func Open(in drivers.In, out drivers.Out) (*Session, error) {
	if in == nil || out == nil {
		return nil, errors.New("both IR-200 music ports are required")
	}
	if err := in.Open(); err != nil {
		return nil, err
	}
	s := &Session{in: in, out: out, replies: make(chan []byte, replyQueueSize), fault: make(chan error, 1)}
	report := func(err error) {
		select {
		case s.fault <- err:
		default:
		}
	}
	stop, err := in.Listen(func(msg []byte, _ int32) {
		if bytes.HasPrefix(msg, header) {
			select {
			case s.replies <- bytes.Clone(msg):
			default:
				report(errors.New("MIDI reply queue overflow"))
			}
		}
	}, drivers.ListenConfig{SysEx: true, OnErr: report})
	if err != nil {
		return nil, errors.Join(err, in.Close())
	}
	if err = out.Open(); err != nil {
		stop()
		return nil, errors.Join(err, in.Close())
	}
	s.stop = stop
	return s, nil
}

// Close stops the listener and closes both ports. It returns any port close errors.
// Subsequent calls to Close return nil.
func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stop == nil {
		return nil
	}
	s.stop()
	s.stop = nil
	return errors.Join(s.in.Close(), s.out.Close())
}

func checksum(data []byte) byte {
	var sum byte
	for _, v := range data {
		sum += v
	}
	return -sum & midiMask
}

type address [4]byte

func midiAddress(n int) address {
	var a address
	for i := len(a) - 1; i >= 0; i-- {
		a[i] = byte(n & midiMask)
		n >>= midiDigitBits
	}
	return a
}

func frame(cmd byte, addr address, data []byte) []byte {
	const commandAndTrailerSize = 3
	msg := make([]byte, 0, len(header)+len(addr)+len(data)+commandAndTrailerSize)
	msg = append(msg, header...)
	msg = append(msg, cmd)
	msg = append(msg, addr[:]...)
	msg = append(msg, data...)
	return append(msg, checksum(msg[len(header)+1:]), endSysEx)
}

type readRequest struct {
	addr address
	dst  []byte
}

func (s *Session) read(ctx context.Context, addr address, size int) ([]byte, error) {
	data := make([]byte, size)
	if err := s.readBatch(ctx, []readRequest{{addr, data}}); err != nil {
		return nil, err
	}
	return data, nil
}

func (s *Session) drainReplies(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-s.fault:
			return err
		case <-s.replies:
		default:
			return nil
		}
	}
}

func (s *Session) readBatch(ctx context.Context, requests []readRequest) error {
	if s.stop == nil {
		return fmt.Errorf("closed IR-200 session")
	}
	ctx, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
	if err := s.drainReplies(ctx); err != nil {
		return err
	}
	pending := make(map[address][]byte, len(requests))
	for _, req := range requests {
		if err := ctx.Err(); err != nil {
			return err
		}
		size := midiAddress(len(req.dst))
		if err := s.out.Send(frame(requestData, req.addr, size[:])); err != nil {
			return err
		}
		pending[req.addr] = req.dst
	}
	for len(pending) > 0 {
		select {
		case <-ctx.Done():
			return fmt.Errorf("read % X: %w", requests[0].addr, ctx.Err())
		case err := <-s.fault:
			return err
		case msg := <-s.replies:
			const commandWidth = 1
			addrStart := len(header) + commandWidth
			dataStart := addrStart + len(address{})
			if len(msg) < dataStart || msg[len(header)] != setData {
				continue
			}
			addr := address(msg[addrStart:dataStart])
			dst, ok := pending[addr]
			if !ok {
				continue
			}
			if err := copyReply(dst, msg, addr, dataStart); err != nil {
				return err
			}
			delete(pending, addr)
		}
	}
	return nil
}

func copyReply(dst, msg []byte, addr address, dataStart int) error {
	const trailerSize = 2
	if len(msg) != dataStart+len(dst)+trailerSize || msg[len(msg)-1] != endSysEx || checksum(msg[len(header)+1:len(msg)-1]) != 0 {
		return fmt.Errorf("invalid IR-200 reply at % X", addr)
	}
	data := msg[dataStart : len(msg)-trailerSize]
	for _, v := range data {
		if v > midiMask {
			return fmt.Errorf("invalid MIDI data at % X", addr)
		}
	}
	copy(dst, data)
	return nil
}

func (s *Session) write(ctx context.Context, addr address, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.out.Send(frame(setData, addr, data)); err != nil {
		return err
	}
	t := time.NewTimer(writeSettle)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
	}
	got, err := s.read(ctx, addr, len(data))
	if err != nil {
		return err
	}
	if !bytes.Equal(got, data) {
		return fmt.Errorf("IR-200 readback differed at % X", addr)
	}
	return nil
}
