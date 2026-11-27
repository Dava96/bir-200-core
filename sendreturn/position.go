package sendreturn

// Position is the effects loop's location in the signal chain.
type Position uint8

// The supported loop positions, before the cabinet or after equalization.
const (
	PreCab Position = iota
	PostEQ
)

// Position returns where the loop is placed in the patch.
func (b *Block) Position() (Position, error) {
	v, err := b.Value(LoopPosition)
	return Position(v), err
}

// SetPosition moves the effects loop in the signal chain.
func (b *Block) SetPosition(position Position) error { return b.Set(LoopPosition, int(position)) }
