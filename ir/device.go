package ir

import (
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// NewSlotFromDevice assembles a backup slot from the device's fixed-width name,
// filename, and wire coefficient records. A zero-length filename yields a nil
// slot. For a populated slot, the function validates and encrypts the coefficients.
func NewSlotFromDevice(name, filename, coefficients []byte) (Slot, error) {
	if len(name) != NameSize || len(filename) != filenameSize || len(coefficients) != WireCoefficientSize {
		return nil, fmt.Errorf("invalid device IR record lengths %d/%d/%d", len(name), len(filename), len(coefficients))
	}
	s := make(Slot)
	if err := s.storeDeviceSlotMetadata(name, filename); err != nil {
		return nil, err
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
	if err := validateCoefficientDigits(coefficients); err != nil {
		return nil, err
	}
	payload := make([]byte, WireCoefficientSize+coefficientPadding)
	copy(payload, coefficients)
	encoded, err := encryptCoefficientPayload(payload)
	if err != nil {
		return nil, err
	}
	s[CoefficientsKey] = encoded
	return s, nil
}

// DeviceSlotMetadata decodes the fixed-width name and filename records of a
// user IR without requiring coefficient data.
func DeviceSlotMetadata(name, filename []byte) (string, string, error) {
	if len(name) != NameSize || len(filename) != filenameSize {
		return "", "", fmt.Errorf("invalid device IR metadata lengths %d/%d", len(name), len(filename))
	}
	s := make(Slot)
	if err := s.storeDeviceSlotMetadata(name, filename); err != nil {
		return "", "", err
	}
	display, err := s.Name()
	if err != nil {
		return "", "", err
	}
	file, err := s.Filename()
	return display, file, err
}

func (s Slot) storeDeviceSlotMetadata(name, filename []byte) error {
	for key, data := range map[string][]byte{NameKey: name, FilenameKey: filename} {
		fields := make([]string, len(data))
		hexbyte.Write(fields, data)
		if err := s.store(key, fields); err != nil {
			return err
		}
	}
	return nil
}

func validateCoefficientDigits(coefficients []byte) error {
	for i, n := range coefficients {
		if n > maxNibble {
			return fmt.Errorf("invalid coefficient digit %02X at %d", n, i)
		}
	}
	return nil
}
