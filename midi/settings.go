package midi

// Channels and special values used by the IR-200 MIDI channel settings.
const (
	FirstChannel          = 1
	LastChannel           = 16
	ReceiveOff            = LastChannel + 1
	TransmitSameAsReceive = LastChannel + 1
	TransmitOff           = TransmitSameAsReceive + 1
)

// Routing choices for the MIDI Thru and USB Thru settings.
const (
	ThruOff = iota
	ThruUSB
	ThruMIDI
	ThruBoth
)

const (
	firstControlChange      = 1
	lastLowControlChange    = 31
	firstHighControlChange  = 64
	lastControlChange       = 95
	highControlChangeOffset = firstHighControlChange - lastLowControlChange - 1

	// ControlChangeOff is the stored index for an unassigned MIDI controller.
	ControlChangeOff = 0
	// MaxControlChangeIndex is the largest stored controller index.
	MaxControlChangeIndex = lastControlChange - highControlChangeOffset
)

// ControlChangeNumber returns the MIDI controller number for a stored index.
// The result is false for an unassigned controller or an invalid index.
func ControlChangeNumber(index int) (int, bool) {
	if index < firstControlChange || index > MaxControlChangeIndex {
		return 0, false
	}
	if index > lastLowControlChange {
		return index + highControlChangeOffset, true
	}
	return index, true
}
