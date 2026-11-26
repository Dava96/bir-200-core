package sr

// Mode selects the return channels and the direct signal mix.
type Mode uint8

const (
	NormalMono Mode = iota
	NormalStereo
	DirectMixMono
	DirectMixStereo
)

func (e *Editor) Mode() (Mode, error)     { v, err := e.Value(LoopMode); return Mode(v), err }
func (e *Editor) SetMode(mode Mode) error { return e.Set(LoopMode, int(mode)) }
