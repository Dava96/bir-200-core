package pedal

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const impulseResponseRecoveryTimeout = time.Minute

type savedIR struct {
	slot   int
	record impulseResponseRecord
}

type ImpulseResponseSwapRecoveryError struct {
	cause    error
	original []savedIR
}

func (e *ImpulseResponseSwapRecoveryError) Error() string {
	return fmt.Sprintf("IR swap recovery incomplete: %v", e.cause)
}

func (e *ImpulseResponseSwapRecoveryError) Unwrap() error { return e.cause }

func (e *ImpulseResponseSwapRecoveryError) Restore(ctx context.Context, s *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restoreIRSlots(ctx, e.original)
}

func (s *Session) restoreIRSlots(ctx context.Context, original []savedIR) error {
	var result error
	for _, v := range original {
		result = errors.Join(result, s.replaceIR(ctx, v.slot, v.record))
	}
	return result
}

func (s *Session) SwapIRSlots(ctx context.Context, first, second int) error {
	for _, slot := range []int{first, second} {
		if err := validIRSlot(slot); err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if first == second {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.readIR(ctx, first)
	if err != nil {
		return err
	}
	b, err := s.readIR(ctx, second)
	if err != nil {
		return err
	}
	if a.equal(b) {
		return nil
	}
	original := []savedIR{{first, a}, {second, b}}
	for i, record := range []impulseResponseRecord{b, a} {
		if err := s.replaceIR(ctx, original[i].slot, record); err != nil {
			return s.recoverIRSwap(ctx, err, original[:i+1])
		}
	}
	return nil
}

func (s *Session) recoverIRSwap(ctx context.Context, cause error, touched []savedIR) error {
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), impulseResponseRecoveryTimeout)
	defer cancel()
	if err := s.restoreIRSlots(recovery, touched); err != nil {
		return &ImpulseResponseSwapRecoveryError{cause: errors.Join(cause, err), original: touched}
	}
	return fmt.Errorf("IR swap failed; originals restored: %w", cause)
}
