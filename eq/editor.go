package eq

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// ALB block keys for memory and system EQ. Channel blocks append _A or _B.
const (
	PatchKey  = "PATCH%EQ"
	SystemKey = "SYSTEM%EQ"
)

type Channel uint8

const (
	A Channel = iota
	B
)

// Editor edits the supplied .alb slices in place. Keep their backing arrays
// attached to the record for the lifetime of the editor.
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

// Linked reads the first byte of PATCH%EQ or SYSTEM%EQ. The enable switch
// for each channel lives in the separate _A or _B block.
func (e *Editor) Linked() (bool, error) {
	if len(e.link) == 0 {
		return false, fmt.Errorf("missing EQ link byte")
	}
	raw, err := hexbyte.Parse(e.link[0])
	if err != nil {
		return false, err
	}
	if raw > switchOn {
		return false, fmt.Errorf("unknown EQ link value 0x%02X", raw)
	}
	return raw == switchOn, nil
}

// SetLinked copies mapped parameters from A to B when enabling the link.
// Unknown extension bytes stay with their original channels.
func (e *Editor) SetLinked(linked bool) error {
	previous, err := e.Linked()
	if err != nil || previous == linked {
		return err
	}
	if linked {
		source := e.channels[A][:parameterCount]
		for offset, token := range source {
			if _, err := hexbyte.Parse(token); err != nil {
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

// Value returns Hz for frequency, the numeric Q factor, dB for gains and
// levels, and 0 or 1 for the enable switch and mode.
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

// Set updates one parameter, mirroring that parameter while linked.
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
	token := hexbyte.Format(raw)
	if linked {
		e.channels[A][p] = token
		e.channels[B][p] = token
	} else {
		e.channels[ch][p] = token
	}
	return nil
}
