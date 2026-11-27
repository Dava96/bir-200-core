package bank

import (
	"fmt"
	"strings"

	"github.com/Dava96/bir-200-core/footswitch"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const (
	NameKey             = "PATCH%COM"
	NameSize            = 16
	InputKey            = "PATCH%INPUT"
	MinInputSetting     = 1
	MaxInputSetting     = 10
	firstPrintableASCII = ' '
	lastPrintableASCII  = '~'
)

func (p *Patch) Name() (string, error) {
	for _, c := range p.name {
		if c < firstPrintableASCII || c > lastPrintableASCII {
			return "", fmt.Errorf("%s: unsupported character %02X", NameKey, c)
		}
	}
	return strings.TrimRight(string(p.name[:]), " "), nil
}

func (p *Patch) SetName(name string) error {
	if len(name) > NameSize {
		return fmt.Errorf("memory name exceeds %d bytes", NameSize)
	}
	var encoded [NameSize]byte
	for i := range encoded {
		encoded[i] = ' '
		if i < len(name) {
			c := name[i]
			if c < firstPrintableASCII || c > lastPrintableASCII {
				return fmt.Errorf("invalid memory name character at byte %d", i)
			}
			encoded[i] = c
		}
	}
	p.name = encoded
	return nil
}

func (p *Patch) InputSetting() (uint8, error) {
	value := p.input[0]
	if value < MinInputSetting || value > MaxInputSetting {
		return 0, fmt.Errorf("%s: unsupported setting %d", InputKey, value)
	}
	return value, nil
}

func (p *Patch) SetInputSetting(value int) error {
	if value < MinInputSetting || value > MaxInputSetting {
		return fmt.Errorf("input setting %d outside %d..%d", value, MinInputSetting, MaxInputSetting)
	}
	p.input[0] = byte(value)
	return nil
}

type switchAssignment struct {
	key   string
	block *footswitch.Block
}

func (p *Patch) switchAssignments() [4]switchAssignment {
	return [...]switchAssignment{
		{footswitch.OnboardDownKey, p.OnboardDown()},
		{footswitch.OnboardUpKey, p.OnboardUp()},
		{footswitch.ExternalCTL1Key, p.ExternalCTL1()},
		{footswitch.ExternalCTL2Key, p.ExternalCTL2()},
	}
}

func (p *Patch) decodeMemory(record EncodedBlocks) error {
	if err := hexbyte.Read(NameKey, record[NameKey], p.name[:]); err != nil {
		return err
	}
	if err := hexbyte.Read(InputKey, record[InputKey], p.input[:]); err != nil {
		return err
	}
	p.takeBlock(record, NameKey, len(p.name))
	p.takeBlock(record, InputKey, len(p.input))
	for _, assignment := range p.switchAssignments() {
		key := assignment.key
		block, err := footswitch.Decode(key, record[key])
		if err != nil {
			return err
		}
		*assignment.block = block
		p.takeBlock(record, key, footswitch.BlockSize)
	}
	return nil
}

func (p *Patch) encodeMemory(out EncodedBlocks) error {
	reserve(out, NameKey, len(p.name))
	hexbyte.Write(out[NameKey], p.name[:])
	reserve(out, InputKey, len(p.input))
	hexbyte.Write(out[InputKey], p.input[:])
	for _, assignment := range p.switchAssignments() {
		key := assignment.key
		reserve(out, key, footswitch.BlockSize)
		if err := assignment.block.EncodeInto(out[key]); err != nil {
			return err
		}
	}
	return nil
}
