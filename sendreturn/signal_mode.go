package sendreturn

// SignalMode describes the effects loop's channel and direct-mix configuration.
type SignalMode uint8

// The loop's normal and direct-mix variants, each in mono or stereo.
const (
	NormalMono SignalMode = iota
	NormalStereo
	DirectMixMono
	DirectMixStereo
)

// SignalMode returns the current loop configuration.
func (b *Block) SignalMode() (SignalMode, error) {
	v, err := b.Value(LoopMode)
	return SignalMode(v), err
}

// SetSignalMode changes the effects loop configuration.
func (b *Block) SetSignalMode(mode SignalMode) error { return b.Set(LoopMode, int(mode)) }
