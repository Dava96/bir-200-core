package ImpulseResponse

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/Dava96/bir-200-core/ImpulseResponse/wav"
)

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
	s[CoefficientsKey], err = json.Marshal(payload)
	return s, err
}

const importNameLength = 16

type WAVImport struct {
	Name         string
	Filename     string
	coefficients []byte
}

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

func NewSlotFromWAV(filename string, data []byte, channel int) (Slot, error) {
	w, err := PrepareWAV(filename, data, channel)
	if err != nil {
		return nil, err
	}
	return NewSlotFromCoefficients(w.Name, w.Filename, w.coefficients)
}

func (w *WAVImport) WireCoefficients() ([]byte, error) { return wireCoefficients(w.coefficients) }

func ConvertWAV(data []byte, channel int) ([]byte, error) { return wav.Convert(data, channel) }
