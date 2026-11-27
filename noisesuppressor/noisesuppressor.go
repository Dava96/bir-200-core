// Package noisesuppressor handles the IR-200's patch noise suppressor.
// Set the threshold to [ThresholdOff] to bypass suppression. Release
// remains independently editable.
package noisesuppressor

// Key identifies the noise suppressor block in an encoded patch.
const Key = "PATCH%NS"

// Parameter identifies a noise suppressor setting.
type Parameter uint8

// The adjustable noise suppressor parameters.
const (
	Threshold Parameter = iota
	Release
	parameterCount
)

// Both parameters use a 0 to 100 scale. ThresholdOff disables suppression.
const (
	MinValue     = 0
	MaxValue     = 100
	ThresholdOff = MinValue
)
