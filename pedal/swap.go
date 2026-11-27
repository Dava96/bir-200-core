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

// ImpulseResponseSwapRecoveryError reports a failed swap whose original records
// could not be restored automatically. Keep the error to retry recovery with
// [ImpulseResponseSwapRecoveryError.Restore]. Its snapshots are held in memory.
type ImpulseResponseSwapRecoveryError struct {
	cause    error
	original []savedImpulseResponse
}

// Error describes the incomplete recovery and its underlying failures.
func (e *ImpulseResponseSwapRecoveryError) Error() string {
	return fmt.Sprintf("IR swap recovery incomplete: %v", e.cause)
}

// Unwrap returns the combined swap and recovery errors.
func (e *ImpulseResponseSwapRecoveryError) Unwrap() error { return e.cause }

// Restore retries writing the original slot contents. Use a session connected
// to the same pedal and restore before editing either slot again.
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

// SwapImpulseResponseSlots exchanges two user IR records, including empty slots,
// using one-based slot numbers. Patch and favorite references keep their slot
// numbers. If a write fails, the session tries to restore the affected slots. An
// ImpulseResponseSwapRecoveryError means that recovery needs to be retried.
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
