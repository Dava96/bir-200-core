package pedal

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"testing"

	"github.com/Dava96/bir-200-core/ir"
)

type irTestPort struct {
	fakePort
	in      *fakeIn
	memory  []byte
	base    int
	writes  int
	corrupt bool
}

func (p *irTestPort) Send(msg []byte) error {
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
		copy(p.memory[pos:], chunk)
		p.writes++
		return nil
	}
	size := int(msg[16])
	data := bytes.Clone(p.memory[pos : pos+size])
	if p.corrupt {
		data[0] ^= 1
	}
	p.in.callback(frame(setData, address(msg[addressOffset:payloadOffset]), data), 0)
	return nil
}
func TestIRUpload(t *testing.T) {
	in := new(fakeIn)
	out := &irTestPort{in: in, base: 0x69*128*128*128 + 0x7e*128*128, memory: make([]byte, 32+260+26832)}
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
	words, err := ir.ConvertWAV(wav, 0)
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
