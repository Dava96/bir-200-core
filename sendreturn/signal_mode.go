package sendreturn

// SignalMode selects the return channels and the direct signal mix.
type SignalMode uint8

const (
	NormalMono SignalMode = iota
	NormalStereo
	DirectMixMono
	DirectMixStereo
)

func (b *Block) SignalMode() (SignalMode, error) {
	v, err := b.Value(LoopMode)
	return SignalMode(v), err
}
func (b *Block) SetSignalMode(mode SignalMode) error { return b.Set(LoopMode, int(mode)) }
