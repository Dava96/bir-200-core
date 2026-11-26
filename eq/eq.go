package eq

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// PatchKey and SystemKey identify the memory EQ block and the system EQ block.
// The key for each channel ends in _A or _B.
const (
	PatchKey  = "PATCH%EQ"
	SystemKey = "SYSTEM%EQ"
)

type Channel uint8

const (
	A Channel = iota
	B
)

// Editor writes directly to the EQ blocks in the record.
// Keep the original channel and link slices in the record while you use the editor.
type Editor struct {
	link     []string
	channels [2][]string
}

func OpenPatch(record map[string][]string) (*Editor, error)  { return open(record, PatchKey) }
func OpenSystem(record map[string][]string) (*Editor, error) { return open(record, SystemKey) }

func open(record map[string][]string, key string) (*Editor, error) {
	e := &Editor{link: record[key], channels: [2][]string{record[key+"_A"], record[key+"_B"]}}
	if len(e.link) < 1 {
		return nil, fmt.Errorf("%s: missing link byte", key)
	}
	for ch, block := range e.channels {
		if len(block) < int(parameterCount) {
			return nil, fmt.Errorf("%s_%c: need %d bytes, got %d", key, 'A'+ch, parameterCount, len(block))
		}
	}
	return e, nil
}

// Linked reads the link switch from the first byte of PATCH%EQ or SYSTEM%EQ.
// The first byte of each channel block contains the enable switch for that channel.
func (e *Editor) Linked() (bool, error) {
	if len(e.link) == 0 {
		return false, fmt.Errorf("missing EQ link byte")
	}
	raw, err := hexbyte.Parse(e.link[0])
	if err != nil {
		return false, err
	}
	return decodeLink(raw)
}

func decodeLink(raw byte) (bool, error) {
	if raw > switchOn {
		return false, fmt.Errorf("unknown EQ link value 0x%02X", raw)
	}
	return raw == switchOn, nil
}

// SetLinked copies the 22 parameters from channel A to channel B when the link changes from off to on.
// Each channel keeps its extension bytes.
func (e *Editor) SetLinked(linked bool) error {
	previous, err := e.Linked()
	if err != nil || previous == linked {
		return err
	}
	if linked {
		source := e.channels[A][:parameterCount]
		for offset, hexString := range source {
			if _, err := hexbyte.Parse(hexString); err != nil {
				return fmt.Errorf("link EQ channel A at offset %d: %w", offset, err)
			}
		}
		copy(e.channels[B][:parameterCount], source)
		e.link[0] = hexbyte.Format(switchOn)
	} else {
		e.link[0] = hexbyte.Format(switchOff)
	}
	return nil
}

func (e *Editor) validate(ch Channel, p Parameter) error {
	if ch > B || p >= parameterCount || int(p) >= len(e.channels[ch]) {
		return fmt.Errorf("invalid EQ channel %d or parameter %d", ch, p)
	}
	return nil
}

// Value returns the frequency in hertz or the gain or level in decibels.
// For Q, Value returns the Q factor. For the enable switch and the mode, Value returns 0 or 1.
func (e *Editor) Value(ch Channel, p Parameter) (float64, error) {
	if err := e.validate(ch, p); err != nil {
		return 0, err
	}
	raw, err := hexbyte.Parse(e.channels[ch][p])
	if err != nil {
		return 0, err
	}
	return p.decode(raw)
}

// Set changes one parameter. If the link is on, Set writes the value to both channels.
func (e *Editor) Set(ch Channel, p Parameter, value float64) error {
	if err := e.validate(ch, p); err != nil {
		return err
	}
	raw, err := p.encode(value)
	if err != nil {
		return err
	}
	linked, err := e.Linked()
	if err != nil {
		return err
	}
	hexString := hexbyte.Format(raw)
	if linked {
		e.channels[A][p] = hexString
		e.channels[B][p] = hexString
	} else {
		e.channels[ch][p] = hexString
	}
	return nil
}
