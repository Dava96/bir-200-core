package pedal

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/bank"
	"gitlab.com/gomidi/midi/v2/drivers"
)

type fakePort struct {
	drivers.Port
	name   string
	closed bool
}

func (p *fakePort) String() string { return p.name }
func (p *fakePort) Open() error    { return nil }
func (p *fakePort) Close() error   { p.closed = true; return nil }

type fakeIn struct {
	fakePort
	callback func([]byte, int32)
}

func (p *fakeIn) Listen(f func([]byte, int32), cfg drivers.ListenConfig) (func(), error) {
	if !cfg.SysEx {
		return nil, errors.New("SysEx disabled")
	}
	p.callback = f
	return func() { p.callback = nil }, nil
}

type fakeOut struct {
	fakePort
	in     *fakeIn
	data   map[address][]byte
	writes []address
	reads  int
	reject address
	bad    bool
}

func (p *fakeOut) Send(msg []byte) error {
	a := address(msg[9:13])
	if msg[8] == setData {
		p.writes = append(p.writes, a)
		if a != p.reject {
			p.data[a] = bytes.Clone(msg[13 : len(msg)-2])
		}
		return nil
	}
	p.reads++
	value := p.data[a]
	if value == nil {
		value = make([]byte, int(msg[15])<<midiDigitBits|int(msg[16]))
	}
	reply := frame(setData, a, value)
	if p.bad {
		reply[len(reply)-2] ^= 1
	}
	p.in.callback(reply, 0)
	return nil
}
func setup(t testing.TB) (*Session, *fakeOut) {
	t.Helper()
	in := new(fakeIn)
	out := &fakeOut{in: in, data: map[address][]byte{{}: {0, 0}}}
	s, err := Open(in, out)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	})
	return s, out
}
func TestFramesAndMemoryAddresses(t *testing.T) {
	want := []byte{0xf0, 0x41, 0x10, 0, 0, 0, 0, 6, 0x11, 0x20, 0, 0x10, 0, 0, 0, 0, 9, 0x47, 0xf7}
	if got := frame(requestData, patchAddress(0, 1), []byte{0, 0, 0, 9}); !bytes.Equal(got, want) {
		t.Fatal(got)
	}
	for _, test := range []struct {
		memory, index int
		addr          address
	}{{1, 1, address{0x20, 0x10, 0x10, 0}}, {19, 1, address{0x22, 0x30, 0x10, 0}}, {128, 16, address{0x30, 2, 0, 0}}} {
		if patchAddress(test.memory, test.index) != test.addr {
			t.Fatal(test)
		}
	}
}

func TestEditAndSave(t *testing.T) {
	s, out := setup(t)
	ctx := context.Background()
	n, _, err := s.ReadLive(ctx)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if err = s.EditLive(ctx, n, func(p *bank.Patch) error { return p.Amp().Set(amp.Gain, 74) }); err != nil {
		t.Fatal(err)
	}
	if len(out.writes) != 1 || out.writes[0] != (address{0x20, 0, 0x10, 0}) {
		t.Fatal(out.writes)
	}
	_, p, err := s.ReadLive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = p.SetName("Store only"); err != nil {
		t.Fatal(err)
	}
	out.reject = address{0x30, 0, 0x10, 0}
	if s.SaveToMemory(ctx, 128, p) == nil {
		t.Fatal("unverified save")
	}
	out.reject = address{}
	out.writes = nil
	if err = s.SaveToMemory(ctx, 128, p); err != nil {
		t.Fatal(err)
	}
	if len(out.writes) != 1 || out.writes[0] != (address{0x30, 0, 0x10, 0}) {
		t.Fatal("retry rewrote successful blocks", out.writes)
	}
	stored, err := s.ReadMemory(ctx, 128)
	if err != nil {
		t.Fatal(err)
	}
	name, err := stored.Name()
	if err != nil || name != "Store only" {
		t.Fatal(name, err)
	}
	_, live, err := s.ReadLive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gain, err := live.Amp().Value(amp.Gain)
	if err != nil || gain != 74 {
		t.Fatal(gain, err)
	}
	if _, ok := out.data[address{0x20, 0, 0, 0}]; ok {
		t.Fatal("save overwrote live name")
	}
}
func TestInterruptedEdit(t *testing.T) {
	s, out := setup(t)
	ctx := context.Background()
	err := s.EditLive(ctx, 1, func(p *bank.Patch) error {
		out.data[address{}] = []byte{0, 1}
		return p.SetName("lost selection")
	})
	if err == nil || len(out.writes) > 0 {
		t.Fatal("wrote to changed memory")
	}
	out.bad = true
	if _, _, err = s.ReadLive(ctx); err == nil {
		t.Fatal("accepted invalid checksum")
	}
	out.bad = false
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err = s.ReadMemory(cancelled, 1); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	for _, n := range []int{0, 129} {
		if _, err = s.ReadMemory(ctx, n); err == nil {
			t.Fatal(n)
		}
	}
}
