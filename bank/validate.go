package bank

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/Dava96/bir-200-core/amp"
	"github.com/Dava96/bir-200-core/cabinet"
	"github.com/Dava96/bir-200-core/eq"
	"github.com/Dava96/bir-200-core/expression"
	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/noisesuppressor"
	"github.com/Dava96/bir-200-core/sendreturn"
)

// DecodeValidatedPatch reads a patch for import. It returns a nil patch if
// decoding or [Patch.Validate] fails.
func DecodeValidatedPatch(blocks EncodedBlocks) (*Patch, error) {
	patch, err := DecodePatch(blocks)
	if err != nil {
		return nil, err
	}
	if err := patch.Validate(); err != nil {
		return nil, err
	}
	return patch, nil
}

// Validate checks the modeled settings, including values stored for inactive
// controls and both channels of a linked pair. It returns the first error.
// Opaque blocks and trailing bytes are checked for hexadecimal encoding and
// kept intact. Use [DecodePatch] to read backup data that may contain settings
// this version of the library does not support.
func (p *Patch) Validate() error {
	if p == nil || p.preservedBlocks == nil {
		return fmt.Errorf("patch has no source record")
	}
	if err := firstError(valueError(p.Name()), valueError(p.InputSetting())); err != nil {
		return err
	}
	for _, check := range []func() error{
		p.validateAmplifier,
		p.validateCabinet,
		p.validateNoiseSuppressor,
		p.validateEffectsLoop,
		p.validateEqualizer,
		p.validateAmbience,
		p.validateSwitchAssignments,
		p.validateExpression,
		p.validatePreservedBlocks,
	} {
		if err := check(); err != nil {
			return err
		}
	}
	return nil
}

func valueError[T any](_ T, err error) error { return err }

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *Patch) validateAmplifier() error {
	for offset := range amp.BlockSize {
		if _, err := p.amplifier.Value(amp.Parameter(offset)); err != nil {
			return err
		}
	}
	return nil
}

func (p *Patch) validateCabinet() error {
	block := &p.cabinet
	if err := firstError(valueError(block.Linked()), valueError(block.OutputMode()), valueError(block.Adjust())); err != nil {
		return err
	}
	for _, channel := range []cabinet.Channel{cabinet.A, cabinet.B} {
		if err := firstError(
			valueError(block.Selection(channel)),
			valueError(block.MicLevel(channel)),
			valueError(block.DirectMix(channel)),
		); err != nil {
			return err
		}
	}
	return nil
}

func (p *Patch) validateNoiseSuppressor() error {
	for offset := range noisesuppressor.BlockSize {
		if _, err := p.noiseSuppressor.Value(noisesuppressor.Parameter(offset)); err != nil {
			return err
		}
	}
	return nil
}

func (p *Patch) validateEffectsLoop() error {
	for _, parameter := range []sendreturn.Parameter{
		sendreturn.Switch, sendreturn.LoopMode, sendreturn.SendLevel,
		sendreturn.ReturnLevel, sendreturn.Adjust, sendreturn.LoopPosition,
	} {
		if _, err := p.effectsLoop.Value(parameter); err != nil {
			return err
		}
	}
	return nil
}

func (p *Patch) validateEqualizer() error {
	block := &p.equalizer
	if _, err := block.Linked(); err != nil {
		return fmt.Errorf("%s: %w", eq.PatchKey, err)
	}
	for _, channel := range []eq.Channel{eq.A, eq.B} {
		for offset := range eq.ChannelSize {
			if _, err := block.Value(channel, eq.Parameter(offset)); err != nil {
				return fmt.Errorf("%s_%c: %w", eq.PatchKey, 'A'+channel, err)
			}
		}
	}
	return nil
}

func (p *Patch) validateAmbience() error {
	block := &p.ambience
	return firstError(
		valueError(block.Mode()), valueError(block.Type()), valueError(block.Time()),
		valueError(block.Tone()), valueError(block.EffectLevel()),
	)
}

func (p *Patch) validateSwitchAssignments() error {
	for _, binding := range p.switchAssignments() {
		if err := firstError(
			valueError(binding.block.Function()), valueError(binding.block.MemoryTarget()),
			valueError(binding.block.SoloMode()), valueError(binding.block.EQTarget()),
		); err != nil {
			return fmt.Errorf("%s: %w", binding.key, err)
		}
	}
	return nil
}

func (p *Patch) validateExpression() error {
	if _, err := p.expressionPedal.Function(); err != nil {
		return fmt.Errorf("%s: %w", expression.Key, err)
	}
	for function := expression.AmpGain; function <= expression.ReturnLevel; function++ {
		for _, endpoint := range []expression.Endpoint{expression.Minimum, expression.Maximum} {
			if _, err := p.expressionPedal.Value(function, endpoint); err != nil {
				return fmt.Errorf("%s: %w", expression.Key, err)
			}
		}
	}
	return nil
}

func (p *Patch) validatePreservedBlocks() error {
	for _, key := range slices.Sorted(maps.Keys(p.preservedBlocks)) {
		values := p.preservedBlocks[key]
		if strings.TrimSpace(key) == "" || len(values) == 0 {
			return fmt.Errorf("invalid opaque patch block %q", key)
		}
		for offset, value := range values {
			if _, err := hexbyte.Parse(value); err != nil {
				return fmt.Errorf("%s[%d]: %w", key, offset, err)
			}
		}
	}
	return nil
}
