package ir

import (
	"encoding/json"
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

func NewSlotFromDevice(name, filename, coefficients []byte) (Slot, error) {
	if len(name) != NameSize || len(filename) != filenameSize || len(coefficients) != WireCoefficientSize {
		return nil, fmt.Errorf("invalid device IR record lengths %d/%d/%d", len(name), len(filename), len(coefficients))
	}
	s := make(Slot)
	for key, data := range map[string][]byte{NameKey: name, FilenameKey: filename} {
		fields := make([]string, len(data))
		hexbyte.Write(fields, data)
		if err := s.store(key, fields); err != nil {
			return nil, err
		}
	}
	if _, err := s.Name(); err != nil {
		return nil, err
	}
	file, err := s.Filename()
	if err != nil {
		return nil, err
	}
	if file == "" {
		return nil, nil
	}
	for i, n := range coefficients {
		if n > maxNibble {
			return nil, fmt.Errorf("invalid coefficient digit %02X at %d", n, i)
		}
	}
	payload := make([]byte, WireCoefficientSize+coefficientPadding)
	copy(payload, coefficients)
	encoded, err := encryptCoefficientPayload(payload)
	if err != nil {
		return nil, err
	}
	s[CoefficientsKey], err = json.Marshal(encoded)
	return s, err
}
