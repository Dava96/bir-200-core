package bank

import (
	"fmt"
	"strings"

	"github.com/Dava96/bir-200-core/assignment"
	"github.com/Dava96/bir-200-core/externalctl"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/onboardfootswitch"
)

// Memory name and input-setting block keys, sizes, and limits.
const (
	NameKey             = "PATCH%COM"
	NameSize            = 16
	InputKey            = "PATCH%INPUT"
	MinInputSetting     = 1
	MaxInputSetting     = 10
	firstPrintableASCII = ' '
	lastPrintableASCII  = '~'
)

// Name returns the memory name with trailing space padding removed. It returns
// an error if the stored name contains bytes outside printable ASCII.
func (p *Patch) Name() (string, error) {
	for _, c := range p.name {
		if c < firstPrintableASCII || c > lastPrintableASCII {
			return "", fmt.Errorf("%s: unsupported character %02X", NameKey, c)
		}
	}
	return strings.TrimRight(string(p.name[:]), " "), nil
}

// SetName accepts up to NameSize bytes of printable ASCII and pads the name
// with spaces for storage.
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

// InputSettingError reports a stored input profile outside the supported range.
type InputSettingError struct {
	Value uint8
}

func (e *InputSettingError) Error() string {
	return fmt.Sprintf("%s: unsupported setting %d", InputKey, e.Value)
}

// InputSetting returns the input profile number for the patch, from 1 to 10.
// An unsupported stored value returns an [InputSettingError].
func (p *Patch) InputSetting() (uint8, error) {
	value := p.input[0]
	if value < MinInputSetting || value > MaxInputSetting {
		return 0, &InputSettingError{Value: value}
	}
	return value, nil
}

// SetInputSetting selects the patch's input profile, from 1 to 10.
func (p *Patch) SetInputSetting(value int) error {
	if value < MinInputSetting || value > MaxInputSetting {
		return fmt.Errorf("input setting %d outside %d..%d", value, MinInputSetting, MaxInputSetting)
	}
	p.input[0] = byte(value)
	return nil
}

type switchAssignment struct {
	key   string
	block *assignment.Assignment
}

func (p *Patch) switchAssignments() [4]switchAssignment {
	return [...]switchAssignment{
		{onboardfootswitch.DownKey, &p.OnboardDown().Assignment},
		{onboardfootswitch.UpKey, &p.OnboardUp().Assignment},
		{externalctl.CTL1Key, &p.ExternalCTL1().Assignment},
		{externalctl.CTL2Key, &p.ExternalCTL2().Assignment},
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
	for _, binding := range p.switchAssignments() {
		key := binding.key
		block, err := assignment.Decode(key, record[key])
		if err != nil {
			return err
		}
		*binding.block = block
		p.takeBlock(record, key, assignment.BlockSize)
	}
	return nil
}

func (p *Patch) encodeMemory(out EncodedBlocks) error {
	reserve(out, NameKey, len(p.name))
	hexbyte.Write(out[NameKey], p.name[:])
	reserve(out, InputKey, len(p.input))
	hexbyte.Write(out[InputKey], p.input[:])
	for _, binding := range p.switchAssignments() {
		key := binding.key
		reserve(out, key, assignment.BlockSize)
		if err := binding.block.EncodeInto(out[key]); err != nil {
			return err
		}
	}
	return nil
}
