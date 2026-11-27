// Package ir converts impulse responses and edits user IR slots.
//
// A backup slot stores metadata and an encrypted payload. [Slot.Coefficients]
// returns little-endian coefficient words, the same form as [ConvertWAV].
// Use [Slot.WireCoefficients] or [WAVImport.WireCoefficients] for the MIDI
// transfer form, which stores one nibble per byte.
package ir

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
)

// Backup field keys and storage limits for a user IR slot.
const (
	NameKey          = "IRDATA%COM"
	FilenameKey      = "IRDATA%FILE"
	CoefficientsKey  = "IRDATA%ENCOEF"
	NameSize         = 32
	MaxFilenameBytes = 128
	lengthDigits     = 4
	filenameSize     = lengthDigits + MaxFilenameBytes*hexbyte.PairWidth
	nibbleBits       = 4
	maxNibble        = 15
	maxASCII         = 127
)

// Slot holds the raw JSON fields for one user impulse response. A nil slot in a
// backup represents an empty entry. Use the constructors for a populated slot.
type Slot map[string]json.RawMessage

func (s Slot) block(key string, size int) ([]string, error) {
	var data []string
	if err := json.Unmarshal(s[key], &data); err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	if len(data) < size {
		return nil, fmt.Errorf("%s: need %d bytes", key, size)
	}
	return data, nil
}
func (s Slot) store(key string, data []string) error {
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	s[key] = raw
	return nil
}

// Name reads the ASCII display name and removes trailing space padding.
func (s Slot) Name() (string, error) {
	block, err := s.block(NameKey, NameSize)
	if err != nil {
		return "", err
	}
	var data [NameSize]byte
	if err := hexbyte.Read(NameKey, block, data[:]); err != nil {
		return "", err
	}
	for _, c := range data {
		if c > maxASCII {
			return "", fmt.Errorf("invalid impulse response name byte %02X", c)
		}
	}
	return strings.TrimRight(string(data[:]), " "), nil
}

// SetName updates the display name in an existing slot. It accepts up to
// NameSize ASCII bytes and pads the remainder with spaces.
func (s Slot) SetName(name string) error {
	block, err := s.block(NameKey, NameSize)
	if err != nil {
		return err
	}
	return s.writeName(block, name)
}
func (s Slot) writeName(block []string, name string) error {
	if len(name) > NameSize {
		return fmt.Errorf("impulse response name exceeds %d bytes", NameSize)
	}
	data := []byte(name + strings.Repeat(" ", NameSize-len(name)))
	for _, c := range data {
		if c > maxASCII {
			return fmt.Errorf("invalid impulse response name byte %02X", c)
		}
	}
	hexbyte.Write(block, data)
	return s.store(NameKey, block)
}

// Filename reads the original UTF-8 filename. An empty string is possible.
// Malformed metadata returns an error.
func (s Slot) Filename() (string, error) {
	b, err := s.block(FilenameKey, filenameSize)
	if err != nil {
		return "", err
	}
	size := 0
	for _, digit := range b[:lengthDigits] {
		n, err := hexbyte.Parse(digit)
		if err != nil || n > maxNibble {
			return "", fmt.Errorf("invalid filename length digit %q", digit)
		}
		size = size<<nibbleBits | int(n)
	}
	if size > MaxFilenameBytes {
		return "", fmt.Errorf("invalid filename length %d", size)
	}
	data := make([]byte, size)
	for i := range data {
		v, err := hexbyte.ReadValue(b, lengthDigits+i*hexbyte.PairWidth, hexbyte.PairWidth)
		if err != nil {
			return "", err
		}
		data[i] = byte(v)
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("invalid UTF-8 filename")
	}
	return string(data), nil
}

// SetFilename updates the filename record in an existing slot. It accepts valid
// UTF-8 up to MaxFilenameBytes bytes.
func (s Slot) SetFilename(name string) error {
	b, err := s.block(FilenameKey, filenameSize)
	if err != nil {
		return err
	}
	return s.writeFilename(b, name)
}
func (s Slot) writeFilename(b []string, name string) error {
	if len(name) > MaxFilenameBytes || !utf8.ValidString(name) {
		return fmt.Errorf("invalid impulse response filename of %d bytes", len(name))
	}
	var raw [filenameSize]byte
	raw[lengthDigits-2], raw[lengthDigits-1] = hexbyte.SplitNibbles(byte(len(name)))
	for i, v := range []byte(name) {
		pos := lengthDigits + i*hexbyte.PairWidth
		raw[pos], raw[pos+1] = hexbyte.SplitNibbles(v)
	}
	hexbyte.Write(b, raw[:])
	return s.store(FilenameKey, b)
}

// EncryptedCoefficients returns the stored encrypted string. Use Coefficients
// to decrypt and validate it.
func (s Slot) EncryptedCoefficients() (string, error) {
	var payload *string
	if err := json.Unmarshal(s[CoefficientsKey], &payload); err != nil {
		return "", err
	}
	if payload == nil {
		return "", fmt.Errorf("missing encrypted coefficients")
	}
	return *payload, nil
}
