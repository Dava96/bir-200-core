// Package onboardfootswitch identifies the patch blocks for the IR-200's
// built-in down and up switches. Each block uses the assignment package's
// switch settings.
package onboardfootswitch

// The encoded patch keys for the built-in down and up switches.
const (
	DownKey = "PATCH%CTRL_FSW_DOWN"
	UpKey   = "PATCH%CTRL_FSW_UP"
)
