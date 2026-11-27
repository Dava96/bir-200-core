package pedal

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const impulseResponseRecoveryTimeout = time.Minute

type savedImpulseResponse struct {
	slot   int
	record impulseResponseRecord
}

type ImpulseResponseSwapRecoveryError struct {
	cause    error
	original []savedImpulseResponse
}

func (e *ImpulseResponseSwapRecoveryError) Error() string {
	return fmt.Sprintf("IR swap recovery incomplete: %v", e.cause)
}

func (e *ImpulseResponseSwapRecoveryError) Unwrap() error { return e.cause }

func (e *ImpulseResponseSwapRecoveryError) Restore(ctx context.Context, s *Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.restoreImpulseResponseSlots(ctx, e.original)
}

func (s *Session) restoreImpulseResponseSlots(ctx context.Context, original []savedImpulseResponse) error {
	var result error
	for _, v := range original {
		result = errors.Join(result, s.replaceImpulseResponse(ctx, v.slot, v.record))
	}
	return result
}

func (s *Session) SwapImpulseResponseSlots(ctx context.Context, first, second int) error {
	for _, slot := range []int{first, second} {
		if err := validImpulseResponseSlot(slot); err != nil {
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
	a, err := s.readImpulseResponse(ctx, first)
	if err != nil {
		return err
	}
	b, err := s.readImpulseResponse(ctx, second)
	if err != nil {
		return err
	}
	if a.equal(b) {
		return nil
	}
	original := []savedImpulseResponse{{first, a}, {second, b}}
	for i, record := range []impulseResponseRecord{b, a} {
		if err := s.replaceImpulseResponse(ctx, original[i].slot, record); err != nil {
			return s.recoverImpulseResponseSwap(ctx, err, original[:i+1])
		}
	}
	return nil
}

func (s *Session) recoverImpulseResponseSwap(ctx context.Context, cause error, touched []savedImpulseResponse) error {
	recovery, cancel := context.WithTimeout(context.WithoutCancel(ctx), impulseResponseRecoveryTimeout)
	defer cancel()
	if err := s.restoreImpulseResponseSlots(recovery, touched); err != nil {
		return &ImpulseResponseSwapRecoveryError{cause: errors.Join(cause, err), original: touched}
	}
	return fmt.Errorf("IR swap failed; originals restored: %w", cause)
}
