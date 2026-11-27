package expression

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// PreferenceKey identifies the system block holding control preferences.
const PreferenceKey = "SYSTEM%CTRL_PREF"
const expressionPreferenceOffset = 4

// Preference specifies where the active pedal settings come from.
type Preference uint8

// Use Memory for per-patch settings or System for global settings.
const (
	Memory Preference = iota
	System
)

// ReadPreference reads the expression pedal source from the system preference block.
func ReadPreference(hexStrings []string) (Preference, error) {
	if len(hexStrings) <= expressionPreferenceOffset {
		return Memory, fmt.Errorf("%s: missing expression preference", PreferenceKey)
	}
	raw, err := hexbyte.Parse(hexStrings[expressionPreferenceOffset])
	if err != nil {
		return Memory, fmt.Errorf("%s[%d]: %w", PreferenceKey, expressionPreferenceOffset, err)
	}
	pref := Preference(raw)
	if pref > System {
		return Memory, fmt.Errorf("unknown expression preference %d", pref)
	}
	return pref, nil
}

// SetPreference updates the expression pedal source in the existing preference
// block. Other control preferences are preserved.
func SetPreference(hexStrings []string, pref Preference) error {
	if len(hexStrings) <= expressionPreferenceOffset {
		return fmt.Errorf("%s: missing expression preference", PreferenceKey)
	}
	if pref > System {
		return fmt.Errorf("unknown expression preference %d", pref)
	}
	hexStrings[expressionPreferenceOffset] = hexbyte.Format(byte(pref))
	return nil
}
