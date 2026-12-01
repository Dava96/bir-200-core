// Package bank decodes individual IR-200 memories and encodes edited patches.
// Use [DecodePatch] on an encoded memory, then edit it through the [Patch]
// methods. [Patch.Encode] writes the edited settings back with any preserved
// blocks. Use [DecodeValidatedPatch] to check a record before importing it.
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

// EncodedBlocks stores one raw patch. Each key identifies a device block and
// each string in its slice represents one byte, in device order.
type EncodedBlocks map[string][]string

// A Patch is an editable IR-200 memory. Use [DecodePatch] to obtain one.
// The zero value cannot be encoded.
//
// The block accessors return pointers into the patch. Changes made through
// those pointers are included in the next call to [Patch.Encode].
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

// ExpressionPedal returns the patch's expression pedal settings.
func (p *Patch) ExpressionPedal() *expression.Block { return &p.expressionPedal }

// Ambience returns the patch's reverb settings.
func (p *Patch) Ambience() *ambience.Block { return &p.ambience }

// Cabinet returns the shared cabinet settings and both channel records.
func (p *Patch) Cabinet() *cabinet.Block { return &p.cabinet }

// Amp returns the amplifier settings.
func (p *Patch) Amp() *amp.Block { return &p.amplifier }

// EQ returns the patch equalizer, including separate channel values.
func (p *Patch) EQ() *eq.Block { return &p.equalizer }

// SendReturn returns the patch's effects loop settings.
func (p *Patch) SendReturn() *sendreturn.Block { return &p.effectsLoop }

// NoiseSuppressor returns the patch's noise gate settings.
func (p *Patch) NoiseSuppressor() *noisesuppressor.Block { return &p.noiseSuppressor }

// OnboardDown returns the assignment for the built-in down footswitch.
func (p *Patch) OnboardDown() *onboardfootswitch.Block { return &p.onboardDown }

// OnboardUp returns the assignment for the built-in up footswitch.
func (p *Patch) OnboardUp() *onboardfootswitch.Block { return &p.onboardUp }

// ExternalCTL1 returns the assignment for external control 1.
func (p *Patch) ExternalCTL1() *externalctl.Block { return &p.externalCTL1 }

// ExternalCTL2 returns the assignment for external control 2.
func (p *Patch) ExternalCTL2() *externalctl.Block { return &p.externalCTL2 }
