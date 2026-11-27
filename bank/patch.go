package bank

import (
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// EncodedBlocks maps block keys to their hexadecimal strings.
type EncodedBlocks map[string][]string

// Patch owns one userPatch record. Use DecodePatch to load it.
type Patch struct {
	amplifier       amp.Block
	noiseSuppressor noisesuppressor.Block
	equalizer       eq.Block
	effectsLoop     sendreturn.Block
	preservedBlocks EncodedBlocks
}

func (p *Patch) Amp() *amp.Block               { return &p.amplifier }
func (p *Patch) EQ() *eq.Block                 { return &p.equalizer }
func (p *Patch) SendReturn() *sendreturn.Block { return &p.effectsLoop }

// NoiseSuppressor returns the noise suppressor for this patch.
func (p *Patch) NoiseSuppressor() *noisesuppressor.Block { return &p.noiseSuppressor }
