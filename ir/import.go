package ImpulseResponse

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/Dava96/bir-200-core/ir/wav"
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

func NewSlotFromWAV(filename string, data []byte, channel int) (Slot, error) {
	filename = path.Base(strings.ReplaceAll(filename, `\`, "/"))
	if filename == "" || filename == "." || filename == "/" || !utf8.ValidString(filename) {
		return nil, fmt.Errorf("invalid WAV filename")
	}
	w, err := wav.Parse(data)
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
	if w.Stereo() {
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
	coefficients, err := w.Convert(channel)
	if err != nil {
		return nil, err
	}
	return NewSlotFromCoefficients(name, filename, coefficients)
}

func ConvertWAV(data []byte, channel int) ([]byte, error) { return wav.Convert(data, channel) }
