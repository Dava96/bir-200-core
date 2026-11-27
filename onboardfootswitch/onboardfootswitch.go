// Package onboardfootswitch identifies the IR-200's built-in down and up switch
// assignments in a patch.
package onboardfootswitch

// The encoded patch keys for the built-in down and up switches.
const (
	DownKey = "PATCH%CTRL_FSW_DOWN"
	UpKey   = "PATCH%CTRL_FSW_UP"
)
