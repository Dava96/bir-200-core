package sendreturn

// Position identifies the location of the loop in the signal path.
type Position uint8

const (
	PreCab Position = iota
	PostEQ
)

func (b *Block) Position() (Position, error) {
	v, err := b.Value(LoopPosition)
	return Position(v), err
}
func (b *Block) SetPosition(position Position) error { return b.Set(LoopPosition, int(position)) }
