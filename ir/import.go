package ir

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"
)

func NewSlotFromCoefficients(name, filename string, coefficients []byte) (Slot, error) {
	if filename == "" {
		return nil, fmt.Errorf("a populated IR slot requires a filename")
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
	w, err := parseWAV(data)
	if err != nil {
		return nil, err
	}
	stem := strings.TrimSuffix(filename, path.Ext(filename))
	runes := []rune(stem)
	if len(runes) > importNameLength {
		runes = runes[:importNameLength]
	}
	for i, r := range runes {
		if r < ' ' || r > '~' {
			runes[i] = '?'
		}
	}
	name := string(runes)
	if w.channels == stereoChannels {
		switch channel {
		case 0:
			name = "[L]" + name
		case 1:
			name = "[R]" + name
		}
	}
	for len(filename) >= MaxFilenameBytes {
		_, n := utf8.DecodeLastRuneInString(filename)
		filename = filename[:len(filename)-n]
	}
	coefficients, err := w.convert(channel)
	if err != nil {
		return nil, err
	}
	return &WAVImport{name, filename, coefficients}, nil
}

func NewSlotFromWAV(filename string, data []byte, channel int) (Slot, error) {
	w, err := PrepareWAV(filename, data, channel)
	if err != nil {
		return nil, err
	}
	return NewSlotFromCoefficients(w.Name, w.Filename, w.coefficients)
}

func (w *WAVImport) WireCoefficients() ([]byte, error) { return wireCoefficients(w.coefficients) }
