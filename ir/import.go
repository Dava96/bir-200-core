package ir

import (
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/Dava96/bir-200-core/ir/wav"
)

// NewSlotFromCoefficients builds a populated slot from a display name, a
// nonempty filename and the fixed-length little-endian coefficient words.
// It encrypts the coefficients for storage in a backup.
func NewSlotFromCoefficients(name, filename string, coefficients []byte) (Slot, error) {
	if filename == "" {
		return nil, fmt.Errorf("a populated impulse response slot requires a filename")
	}
	s := make(Slot)
	if err := s.writeName(make([]string, NameSize), name); err != nil {
		return nil, err
	}
	if err := s.writeFilename(make([]string, filenameSize), filename); err != nil {
		return nil, err
	}
	payload, err := encryptCoefficients(coefficients)
	if err != nil {
		return nil, err
	}
	s[CoefficientsKey] = payload
	return s, nil
}

const importNameLength = 16

// WAVImport contains the metadata and converted coefficients for one channel.
type WAVImport struct {
	// Name is the generated display name.
	Name string
	// Filename is the UTF-8 base filename stored in the slot.
	Filename     string
	coefficients []byte
}

// PrepareWAV converts one channel and derives the slot metadata from filename.
// The display name uses up to 16 characters of the filename stem, substitutes
// question marks for nonprintable and non-ASCII characters, and prefixes stereo
// channels with [L] or [R]. The base filename is limited to 127 UTF-8 bytes.
func PrepareWAV(filename string, data []byte, channel int) (*WAVImport, error) {
	filename = path.Base(strings.ReplaceAll(filename, `\`, "/"))
	if filename == "" || filename == "." || filename == "/" || !utf8.ValidString(filename) {
		return nil, fmt.Errorf("invalid WAV filename")
	}
	w, err := wav.Parse(data)
	if err != nil {
		return nil, err
	}
	coefficients, err := w.Convert(channel)
	if err != nil {
		return nil, err
	}
	name := wavImportName(filename, w.Stereo(), channel)
	for len(filename) >= MaxFilenameBytes {
		_, n := utf8.DecodeLastRuneInString(filename)
		filename = filename[:len(filename)-n]
	}
	return &WAVImport{Name: name, Filename: filename, coefficients: coefficients}, nil
}

func wavImportName(filename string, stereo bool, channel int) string {
	stem := strings.TrimSuffix(filename, path.Ext(filename))
	runes := []rune(stem)
	runes = runes[:min(len(runes), importNameLength)]
	for i, r := range runes {
		if r < ' ' || r > '~' {
			runes[i] = '?'
		}
	}
	if stereo {
		if channel == 0 {
			return "[L]" + string(runes)
		}
		return "[R]" + string(runes)
	}
	return string(runes)
}

// NewSlotFromWAV converts one WAV channel into a populated backup slot. Channel
// 0 selects mono or stereo left, and channel 1 selects stereo right. Use
// [PrepareWAV] to prepare metadata and coefficients for transfer to the pedal.
func NewSlotFromWAV(filename string, data []byte, channel int) (Slot, error) {
	w, err := PrepareWAV(filename, data, channel)
	if err != nil {
		return nil, err
	}
	return NewSlotFromCoefficients(w.Name, w.Filename, w.coefficients)
}

// WireCoefficients returns the converted coefficients as one nibble per byte,
// ready for transfer to the pedal.
func (w *WAVImport) WireCoefficients() ([]byte, error) { return wireCoefficients(w.coefficients) }

// ConvertWAV converts a WAV channel into the IR-200's little-endian coefficient
// words. Channel 0 is mono or stereo left, and channel 1 is stereo right.
func ConvertWAV(data []byte, channel int) ([]byte, error) { return wav.Convert(data, channel) }
