package sendreturn

// Position identifies the location of the loop in the signal path.
type Position uint8

const (
	PreCab Position = iota
	PostEQ
)

func (e *Editor) Position() (Position, error) {
	v, err := e.Value(LoopPosition)
	return Position(v), err
}
func (e *Editor) SetPosition(position Position) error { return e.Set(LoopPosition, int(position)) }

func (b *Block) Position() (Position, error) {
	v, err := b.Value(LoopPosition)
	return Position(v), err
}
func (b *Block) SetPosition(position Position) error { return b.Set(LoopPosition, int(position)) }
