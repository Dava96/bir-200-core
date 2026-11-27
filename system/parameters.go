package system

const (
	AutoOffDisabled = iota
	AutoOffTenHours
	AutoOffTwentyMinutes
)
const (
	USBVendor = 1 + iota
	USBGeneric
)
const (
	PerMemory = iota
	SystemWide
)
const (
	MaxPhonesLevel     = 100
	MaxOutputType      = 10
	MaxUSBLevel        = 200
	MaxMemory          = 128
	MaxThruMode        = 3
	MaxReceiveChannel  = 17
	MaxTransmitChannel = 18
	MaxCCIndex         = 63
	MaxContrast        = 16
	MaxInputSetting    = 10
	MinInputGain       = -20
	MaxInputGain       = 20
)

const (
	PhonesVolume Parameter = iota
	PhonesAmbienceLevel
	OutputAType
	OutputBType
	MemoryRangeMin
	MemoryRangeMax
	USBMode
	VendorDryOutLevel
	VendorEffectsInLevel
	VendorEffectsOutLevel
	VendorMixInLevel
	GenericEffectsOutLevel
	GenericMixInLevel
	VendorLoopbackLevel
	GenericLoopbackLevel
	MIDIThru
	USBThru
	MIDIReceiveChannel
	MIDITransmitChannel
	CCMemoryDownIndex
	CCMemoryUpIndex
	CCAmpGainIndex
	CCAmpLevelIndex
	CCAmpSoloSwitchIndex
	CCAmpSoloLevelIndex
	CCExternalCTL1Index
	CCExternalCTL2Index
	CCExpressionIndex
	CCBypassIndex
	AutoOff
	LCDContrast
	DisplayMode
	CabinetDisplay
	PlayCursor
	InputPreference
	InputSetting1
	InputSetting2
	InputSetting3
	InputSetting4
	InputSetting5
	InputSetting6
	InputSetting7
	InputSetting8
	InputSetting9
	InputSetting10
	DownPreference
	UpPreference
	CTL1Preference
	CTL2Preference
	ExpressionPreference
	SelectedMemory
)

var parameters = [...]layout{
	PhonesVolume:           {"SYSTEM%PHONES", 0, 1, 0, 0, MaxPhonesLevel},
	PhonesAmbienceLevel:    {"SYSTEM%PHONES", 2, 1, 0, 0, MaxPhonesLevel},
	OutputAType:            {"SYSTEM%OUT_A", 0, 1, 0, 0, MaxOutputType},
	OutputBType:            {"SYSTEM%OUT_B", 0, 1, 0, 0, MaxOutputType},
	MemoryRangeMin:         {"SYSTEM%MEMEXT", 0, 1, -1, 1, MaxMemory},
	MemoryRangeMax:         {"SYSTEM%MEMEXT", 1, 1, -1, 1, MaxMemory},
	USBMode:                {"SYSTEM%USB", 0, 1, -1, 1, USBGeneric},
	VendorDryOutLevel:      {"SYSTEM%USB", 1, 2, 0, 0, MaxUSBLevel},
	VendorEffectsInLevel:   {"SYSTEM%USB", 3, 2, 0, 0, MaxUSBLevel},
	VendorEffectsOutLevel:  {"SYSTEM%USB", 5, 2, 0, 0, MaxUSBLevel},
	VendorMixInLevel:       {"SYSTEM%USB", 7, 2, 0, 0, MaxUSBLevel},
	GenericEffectsOutLevel: {"SYSTEM%USB", 9, 2, 0, 0, MaxUSBLevel},
	GenericMixInLevel:      {"SYSTEM%USB", 11, 2, 0, 0, MaxUSBLevel},
	VendorLoopbackLevel:    {"SYSTEM%USB", 14, 2, 0, 0, MaxUSBLevel},
	GenericLoopbackLevel:   {"SYSTEM%USB", 17, 2, 0, 0, MaxUSBLevel},
	MIDIThru:               {"SYSTEM%MIDI", 0, 1, 0, 0, MaxThruMode},
	USBThru:                {"SYSTEM%MIDI", 1, 1, 0, 0, MaxThruMode},
	MIDIReceiveChannel:     {"SYSTEM%MIDI", 2, 1, -1, 1, MaxReceiveChannel},
	MIDITransmitChannel:    {"SYSTEM%MIDI", 3, 1, -1, 1, MaxTransmitChannel},
	CCMemoryDownIndex:      {"SYSTEM%MIDI", 8, 1, 0, 0, MaxCCIndex},
	CCMemoryUpIndex:        {"SYSTEM%MIDI", 9, 1, 0, 0, MaxCCIndex},
	CCAmpGainIndex:         {"SYSTEM%MIDI", 10, 1, 0, 0, MaxCCIndex},
	CCAmpLevelIndex:        {"SYSTEM%MIDI", 11, 1, 0, 0, MaxCCIndex},
	CCAmpSoloSwitchIndex:   {"SYSTEM%MIDI", 12, 1, 0, 0, MaxCCIndex},
	CCAmpSoloLevelIndex:    {"SYSTEM%MIDI", 13, 1, 0, 0, MaxCCIndex},
	CCExternalCTL1Index:    {"SYSTEM%MIDI", 14, 1, 0, 0, MaxCCIndex},
	CCExternalCTL2Index:    {"SYSTEM%MIDI", 15, 1, 0, 0, MaxCCIndex},
	CCExpressionIndex:      {"SYSTEM%MIDI", 16, 1, 0, 0, MaxCCIndex},
	CCBypassIndex:          {"SYSTEM%MIDI", 17, 1, 0, 0, MaxCCIndex},
	AutoOff:                {"SYSTEM%PREF", 0, 1, 0, 0, AutoOffTwentyMinutes},
	LCDContrast:            {"SYSTEM%PREF", 1, 1, -1, 1, MaxContrast},
	DisplayMode:            {"SYSTEM%PREF", 2, 1, 0, 0, 1},
	CabinetDisplay:         {"SYSTEM%PREF", 4, 1, 0, 0, 1},
	PlayCursor:             {"SYSTEM%PREF", 5, 1, 0, 0, 1},
	InputPreference:        {"SYSTEM%INPUT", 0, 1, 0, 0, MaxInputSetting},
	InputSetting1:          {"SYSTEM%INPUT", 1, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting2:          {"SYSTEM%INPUT", 2, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting3:          {"SYSTEM%INPUT", 3, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting4:          {"SYSTEM%INPUT", 4, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting5:          {"SYSTEM%INPUT", 5, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting6:          {"SYSTEM%INPUT", 6, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting7:          {"SYSTEM%INPUT", 7, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting8:          {"SYSTEM%INPUT", 8, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting9:          {"SYSTEM%INPUT", 9, 1, MaxInputGain, MinInputGain, MaxInputGain},
	InputSetting10:         {"SYSTEM%INPUT", 10, 1, MaxInputGain, MinInputGain, MaxInputGain},
	DownPreference:         {"SYSTEM%CTRL_PREF", 0, 1, 0, 0, 1},
	UpPreference:           {"SYSTEM%CTRL_PREF", 1, 1, 0, 0, 1},
	CTL1Preference:         {"SYSTEM%CTRL_PREF", 2, 1, 0, 0, 1},
	CTL2Preference:         {"SYSTEM%CTRL_PREF", 3, 1, 0, 0, 1},
	ExpressionPreference:   {"SYSTEM%CTRL_PREF", 4, 1, 0, 0, 1},
	SelectedMemory:         {"SETUP%COM", 0, 2, -1, 1, MaxMemory},
}

const (
	AmpEnabled Switch = iota
	CabinetEnabled
	AmbienceEnabled
	PhonesSurround
	OutputsLinked
	VendorLoopback
	GenericLoopback
	ReceiveProgramChange
	TransmitProgramChange
	ReceiveControlChange
	TransmitControlChange
	PanelLock
	ExpressionHold
)

var switches = [...]layout{
	AmpEnabled:            {"SYSTEM%MODULE", 0, 1, 0, 0, 1},
	CabinetEnabled:        {"SYSTEM%MODULE", 1, 1, 0, 0, 1},
	AmbienceEnabled:       {"SYSTEM%MODULE", 2, 1, 0, 0, 1},
	PhonesSurround:        {"SYSTEM%PHONES", 1, 1, 0, 0, 1},
	OutputsLinked:         {"SYSTEM%OUT", 0, 1, 0, 0, 1},
	VendorLoopback:        {"SYSTEM%USB", 13, 1, 0, 0, 1},
	GenericLoopback:       {"SYSTEM%USB", 16, 1, 0, 0, 1},
	ReceiveProgramChange:  {"SYSTEM%MIDI", 4, 1, 0, 0, 1},
	TransmitProgramChange: {"SYSTEM%MIDI", 5, 1, 0, 0, 1},
	ReceiveControlChange:  {"SYSTEM%MIDI", 6, 1, 0, 0, 1},
	TransmitControlChange: {"SYSTEM%MIDI", 7, 1, 0, 0, 1},
	PanelLock:             {"SYSTEM%PREF", 3, 1, 0, 0, 1},
	ExpressionHold:        {"SYSTEM%PREF", 6, 1, 0, 0, 1},
}
