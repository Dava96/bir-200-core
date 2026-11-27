package expression

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

const PreferenceKey = "SYSTEM%CTRL_PREF"
const expressionPreferenceOffset = 4

type Preference uint8

const (
	Memory Preference = iota
	System
)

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
