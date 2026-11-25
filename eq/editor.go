package eq

import (
	"fmt"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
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

func OpenPatch(record map[string][]string) (*Editor, error)  { return open(record, "PATCH%EQ") }
func OpenSystem(record map[string][]string) (*Editor, error) { return open(record, "SYSTEM%EQ") }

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

func (e *Editor) Linked() (bool, error) {
	if len(e.link) == 0 {
		return false, fmt.Errorf("missing EQ link byte")
	}
	raw, err := hexbyte.Parse(e.link[0])
	if err != nil {
		return false, err
	}
	if raw > 1 {
		return false, fmt.Errorf("unknown EQ link value 0x%02X", raw)
	}
	return raw == 1, nil
}

// SetLinked copies mapped parameters from A to B when enabling the link.
// Unknown extension bytes stay with their original channels.
func (e *Editor) SetLinked(linked bool) error {
	previous, err := e.Linked()
	if err != nil || previous == linked {
		return err
	}
	if linked {
		copy(e.channels[B][:parameterCount], e.channels[A][:parameterCount])
		e.link[0] = "01"
	} else {
		e.link[0] = "00"
	}
	return nil
}

func (e *Editor) validate(ch Channel, p Parameter) error {
	if ch > B || p < 0 || p >= parameterCount || int(p) >= len(e.channels[ch]) {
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
	e.channels[ch][p] = token
	if linked {
		e.channels[1-ch][p] = token
	}
	return nil
}
