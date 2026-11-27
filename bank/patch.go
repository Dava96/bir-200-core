package bank

import (
	"github.com/Dava96/bir-200-core/ambience"
	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/externalctl"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/onboardfootswitch"
	"github.com/Dava96/bir-200-core/sendreturn"
)

type EncodedBlocks map[string][]string

type Patch struct {
	name                       [NameSize]byte
	input                      [1]byte
	onboardDown, onboardUp     onboardfootswitch.Block
	externalCTL1, externalCTL2 externalctl.Block
	expressionPedal            expression.Block
	ambience                   ambience.Block
	cabinet                    cabinet.Block
	amplifier                  amp.Block
	noiseSuppressor            noisesuppressor.Block
	equalizer                  eq.Block
	effectsLoop                sendreturn.Block
	preservedBlocks            EncodedBlocks
}

func (p *Patch) ExpressionPedal() *expression.Block { return &p.expressionPedal }
func (p *Patch) Ambience() *ambience.Block          { return &p.ambience }
func (p *Patch) Cabinet() *cabinet.Block            { return &p.cabinet }
func (p *Patch) Amp() *amp.Block                    { return &p.amplifier }
func (p *Patch) EQ() *eq.Block                      { return &p.equalizer }
func (p *Patch) SendReturn() *sendreturn.Block      { return &p.effectsLoop }

func (p *Patch) NoiseSuppressor() *noisesuppressor.Block { return &p.noiseSuppressor }

func (p *Patch) OnboardDown() *onboardfootswitch.Block { return &p.onboardDown }
func (p *Patch) OnboardUp() *onboardfootswitch.Block   { return &p.onboardUp }
func (p *Patch) ExternalCTL1() *externalctl.Block      { return &p.externalCTL1 }
func (p *Patch) ExternalCTL2() *externalctl.Block      { return &p.externalCTL2 }
