package noisesuppressor

const Key = "PATCH%NS"

type Parameter uint8

const (
	Threshold Parameter = iota
	Release
	parameterCount
)

const (
	MinValue     = 0
	MaxValue     = 100
	ThresholdOff = MinValue
)
