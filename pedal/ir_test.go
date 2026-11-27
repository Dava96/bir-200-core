package pedal

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	ImpulseResponse "github.com/Dava96/bir-200-core/ir"
)

type impulseResponseTestPort struct {
	fakePort
	in                 *fakeIn
	memory             []byte
	base               int
	writes             int
	corrupt            bool
	trimFilenameWrites bool
}

func (p *impulseResponseTestPort) Send(msg []byte) error {
	const addressOffset = 9
	const payloadOffset = 13
	n := 0
	for _, v := range msg[addressOffset:payloadOffset] {
		n = n*128 + int(v)
	}
	pos := n - p.base
	if checksum(msg[addressOffset:len(msg)-1]) != 0 || pos < 0 || pos >= len(p.memory) {
		return errors.New("invalid message")
	}
	if msg[8] == setData {
		chunk := msg[payloadOffset : len(msg)-2]
		if len(chunk) > 240 || pos+len(chunk) > len(p.memory) {
			return errors.New("invalid write extent")
		}
		if p.trimFilenameWrites {
			chunk = p.filenameWrite(pos, chunk)
		}
		copy(p.memory[pos:], chunk)
		p.writes++
		return nil
	}
	if msg[15] > 1 || msg[16] > 127 {
		return errors.New("invalid read size encoding")
	}
	size := int(msg[15])*128 + int(msg[16])
	data := bytes.Clone(p.memory[pos : pos+size])
	if p.corrupt {
		data[0] ^= 1
	}
	p.in.callback(frame(setData, address(msg[addressOffset:payloadOffset]), data), 0)
	return nil
}

func (p *impulseResponseTestPort) filenameWrite(pos int, chunk []byte) []byte {
	offset := pos % impulseResponseSlotStride
	if offset < impulseResponseFileOffset || offset >= impulseResponseCoefficientOffset {
		return chunk
	}
	start := pos - offset + impulseResponseFileOffset
	digits := p.memory[start : start+filenameLengthWidth]
	if offset == impulseResponseFileOffset {
		digits = chunk[:filenameLengthWidth]
	}
	length := 0
	for _, digit := range digits {
		length = length*filenameLengthRadix + int(digit)
	}
	end := impulseResponseFileOffset + filenameLengthWidth + length*2
	return chunk[:min(len(chunk), max(0, end-offset))]
}

func TestImpulseResponseUpload(t *testing.T) {
	in := new(fakeIn)
	out := &impulseResponseTestPort{in: in, base: 0x69*128*128*128 + 0x7e*128*128, memory: make([]byte, 32+260+26832)}
	s, err := Open(in, out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	wav := make([]byte, 44+2048)
	copy(wav, "RIFF")
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], 48000)
	binary.LittleEndian.PutUint32(wav[28:], 96000)
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	binary.LittleEndian.PutUint32(wav[40:], 2048)
	for i := range 1024 {
		v := int16(5000 / (1 + i/8))
		if i%10 < 5 {
			v = -v
		}
		binary.LittleEndian.PutUint16(wav[44+2*i:], uint16(v))
	}
	ctx := context.Background()
	for _, slot := range []int{0, 129} {
		if s.ImportWAV(ctx, slot, "test.wav", wav, 0) == nil {
			t.Fatal(slot)
		}
	}
	if s.ImportWAV(ctx, 128, "bad.wav", nil, 0) == nil || out.writes != 0 {
		t.Fatal("invalid input wrote to pedal")
	}
	if err := s.ImportWAV(ctx, 128, "test.wav", wav, 0); err != nil {
		t.Fatal(err)
	}
	if string(bytes.TrimRight(out.memory[:32], " ")) != "test" || !bytes.Equal(out.memory[32:38], []byte{0, 0, 0, 8, 7, 4}) {
		t.Fatal("incorrect metadata")
	}
	words, err := ImpulseResponse.ConvertWAV(wav, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(words); i += 4 {
		var got uint32
		for _, n := range out.memory[292+i*2 : 292+i*2+8] {
			got = got<<4 | uint32(n)
		}
		if got != binary.LittleEndian.Uint32(words[i:]) {
			t.Fatal("incorrect coefficient", i)
		}
	}
	out.corrupt = true
	if s.ImportWAV(ctx, 128, "test.wav", wav, 0) == nil {
		t.Fatal("accepted corrupt readback")
	}
}

type swapTestPort struct {
	*impulseResponseTestPort
	failAddress  address
	disconnected bool
}

func (p *swapTestPort) Send(msg []byte) error {
	if p.disconnected {
		return errors.New("disconnected")
	}
	if msg[8] == setData && address(msg[9:13]) == p.failAddress {
		p.disconnected = true
		return errors.New("disconnected")
	}
	return p.impulseResponseTestPort.Send(msg)
}

func TestPedalSwapImpulseResponseSlotsAndRecovery(t *testing.T) {
	in := new(fakeIn)
	device := &swapTestPort{impulseResponseTestPort: &impulseResponseTestPort{in: in, base: impulseResponseBase, memory: make([]byte, impulseResponseSlotStride*2), trimFilenameWrites: true}}
	s, err := Open(in, device)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	device.memory[0] = 'A'
	device.memory[impulseResponseFileOffset+3] = 1
	device.memory[impulseResponseFileOffset+4] = 7
	device.memory[impulseResponseCoefficientOffset-1] = 3
	device.memory[impulseResponseCoefficientOffset+ImpulseResponse.WireCoefficientSize-1] = 1
	orig := bytes.Clone(device.memory)
	ctx := context.Background()
	for _, pair := range [][2]int{{0, 2}, {1, 129}} {
		if s.SwapImpulseResponseSlots(ctx, pair[0], pair[1]) == nil {
			t.Fatal(pair)
		}
	}
	if err := s.SwapImpulseResponseSlots(ctx, 1, 1); err != nil || device.writes != 0 {
		t.Fatal(err)
	}
	if err := s.SwapImpulseResponseSlots(ctx, 1, 2); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(device.memory[:impulseResponseSlotStride], orig[impulseResponseSlotStride:]) || !bytes.Equal(device.memory[impulseResponseSlotStride:], orig[:impulseResponseSlotStride]) {
		t.Fatal("slot data not exchanged")
	}
	swapped := bytes.Clone(device.memory)
	device.failAddress = impulseResponseAddress(2, impulseResponseCoefficientOffset)
	err = s.SwapImpulseResponseSlots(ctx, 1, 2)
	var recovery *ImpulseResponseSwapRecoveryError
	if !errors.As(err, &recovery) {
		t.Fatal("missing recovery snapshots", err)
	}
	device.disconnected = false
	device.failAddress = address{}
	if err := recovery.Restore(ctx, s); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(swapped, device.memory) {
		t.Fatal("failed swap lost original IR data")
	}
}

type reorderedReplyPort struct {
	fakePort
	in       *fakeIn
	requests [][]byte
	batches  []int
	sent     int
}

func (p *reorderedReplyPort) Send(request []byte) error {
	p.sent++
	p.requests = append(p.requests, request)
	if len(p.requests) != p.batches[0] {
		return nil
	}
	for i := len(p.requests) - 1; i >= 0; i-- {
		msg := p.requests[i]
		size := int(msg[15])*128 + int(msg[16])
		if msg[15] > 1 || msg[16] > 127 || size > 240 {
			return errors.New("invalid seven-bit request length")
		}
		index := p.sent - len(p.requests) + i
		reply := frame(setData, address(msg[9:13]), bytes.Repeat([]byte{byte(index)}, size))
		p.in.callback(reply, 0)
		if i == len(p.requests)-1 {
			p.in.callback(reply, 0)
		}
	}
	p.batches = p.batches[1:]
	p.requests = nil
	return nil
}

func TestCoefficientReadWindows(t *testing.T) {
	const fullChunk = 240
	const tail = 13
	in := new(fakeIn)
	out := &reorderedReplyPort{in: in, batches: []int{8, 2}}
	s, err := Open(in, out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := s.Close(); err != nil {
			t.Error(err)
		}
	}()
	data := make([]byte, 9*fullChunk+tail)
	if err := s.readImpulseResponseSection(context.Background(), 128, impulseResponseSection{impulseResponseCoefficientOffset, data}); err != nil {
		t.Fatal(err)
	}
	if len(out.batches) != 0 || out.sent != 10 {
		t.Fatalf("sent %d requests", out.sent)
	}
	for i, v := range data {
		if v != byte(i/fullChunk) {
			t.Fatalf("byte %d came from chunk %d", i, v)
		}
	}
}
