package bank

import (
	"github.com/Dava96/bir-200-core/alb"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// HexString is the source text for one byte. It can contain malformed text.
type HexString = string

// EncodedBlocks maps block keys to their hexadecimal strings.
type EncodedBlocks map[alb.BlockKey][]HexString

// Patch owns one userPatch record. Use DecodePatch to load it.
type Patch struct {
	amplifier       amp.Block
	equalizer       eq.Block
	effectsLoop     sendreturn.Block
	preservedBlocks EncodedBlocks
}

func (p *Patch) Amp() *amp.Block               { return &p.amplifier }
func (p *Patch) EQ() *eq.Block                 { return &p.equalizer }
func (p *Patch) SendReturn() *sendreturn.Block { return &p.effectsLoop }
