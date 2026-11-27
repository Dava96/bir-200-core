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

type Session struct {
	mu      sync.Mutex
	in      drivers.In
	out     drivers.Out
	stop    func()
	replies chan []byte
	fault   chan error
}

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

func frame(cmd byte, addr address, data []byte) []byte {
	msg := append(bytes.Clone(header), cmd)
	msg = append(msg, addr[:]...)
	msg = append(msg, data...)
	return append(msg, checksum(msg[len(header)+1:]), endSysEx)
}

func (s *Session) read(ctx context.Context, addr address, size int) ([]byte, error) {
	if s.stop == nil {
		return nil, errors.New("closed IR-200 session")
	}
	ctx, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()
drain:
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case err := <-s.fault:
			return nil, err
		case <-s.replies:
		default:
			break drain
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.out.Send(frame(requestData, addr, []byte{0, 0, 0, byte(size)})); err != nil {
		return nil, err
	}
	prefix := append(bytes.Clone(header), setData)
	prefix = append(prefix, addr[:]...)
	for {
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("read % X: %w", addr, ctx.Err())
		case err := <-s.fault:
			return nil, err
		case msg := <-s.replies:
			if !bytes.HasPrefix(msg, prefix) {
				continue
			}
			const trailerSize = 2
			if len(msg) != len(prefix)+size+trailerSize || msg[len(msg)-1] != endSysEx || checksum(msg[len(header)+1:len(msg)-1]) != 0 {
				return nil, fmt.Errorf("invalid IR-200 reply at % X", addr)
			}
			data := msg[len(prefix) : len(msg)-trailerSize]
			for _, v := range data {
				if v > midiMask {
					return nil, fmt.Errorf("invalid MIDI data at % X", addr)
				}
			}
			return data, nil
		}
	}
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
