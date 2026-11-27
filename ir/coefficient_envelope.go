package ir

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/Dava96/bir-200-core/internal/hexbyte"
	"github.com/Dava96/bir-200-core/ir/wav"
)

const (
	coefficientWordCount   = wav.CoefficientWordCount
	coefficientWordBytes   = wav.CoefficientWordBytes
	coefficientWordNibbles = 2 * coefficientWordBytes
	coefficientBinarySize  = coefficientWordCount * coefficientWordBytes
	// WireCoefficientSize is the length of the device coefficient record in bytes.
	WireCoefficientSize = coefficientWordCount * coefficientWordNibbles
	coefficientPadding  = aes.BlockSize - WireCoefficientSize%aes.BlockSize
	coefficientKey      = "\xf7\x98\x63\xc9\x53\x0d\x56\x9c\xe2\xba\xa8\x98\x7e\xd4\x75\x04"
	coefficientIV       = "\xd0\x65\x49\x7b\x06\xbe\x5c\x52\xa8\x5f\x5b\xd6\xea\xd6\x59\x37"
)

func encryptCoefficients(words []byte) (json.RawMessage, error) {
	if len(words) != coefficientBinarySize {
		return nil, fmt.Errorf("impulse response coefficients: need %d bytes, got %d", coefficientBinarySize, len(words))
	}

	payload := make([]byte, WireCoefficientSize+coefficientPadding)
	encodeCoefficientNibbles(payload, words)
	return encryptCoefficientPayload(payload)
}

func encryptCoefficientPayload(payload []byte) (json.RawMessage, error) {
	for i := WireCoefficientSize; i < len(payload); i++ {
		payload[i] = coefficientPadding
	}
	block, err := aes.NewCipher([]byte(coefficientKey))
	if err != nil {
		return nil, err
	}
	cipher.NewCBCEncrypter(block, []byte(coefficientIV)).CryptBlocks(payload, payload)
	const hexByteWidth = 2
	const quotes = "\"\""
	raw := make(json.RawMessage, hex.EncodedLen(len(payload))+len(quotes))
	raw[0], raw[len(raw)-1] = '"', '"'
	for i, value := range payload {
		copy(raw[1+i*hexByteWidth:], hexbyte.Format(value))
	}
	return raw, nil
}

// Coefficients decrypts the slot payload and returns the coefficient words as
// little-endian bytes.
func (s Slot) Coefficients() ([]byte, error) {
	digits, err := s.decryptCoefficientDigits()
	if err != nil {
		return nil, err
	}
	return decodeCoefficientWords(digits)
}

// WireCoefficients decrypts the slot payload and returns the device transfer
// format, one nibble per byte.
func (s Slot) WireCoefficients() ([]byte, error) {
	digits, err := s.decryptCoefficientDigits()
	if err != nil {
		return nil, err
	}
	if err := validateCoefficientDigits(digits); err != nil {
		return nil, err
	}
	return digits, nil
}

func (s Slot) decryptCoefficientDigits() ([]byte, error) {
	encoded, err := s.EncryptedCoefficients()
	if err != nil {
		return nil, err
	}
	if len(encoded) != hex.EncodedLen(WireCoefficientSize+coefficientPadding) {
		return nil, fmt.Errorf("invalid encrypted impulse response payload length %d", len(encoded))
	}
	payload, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("invalid encrypted impulse response payload: %w", err)
	}
	block, err := aes.NewCipher([]byte(coefficientKey))
	if err != nil {
		return nil, err
	}
	cipher.NewCBCDecrypter(block, []byte(coefficientIV)).CryptBlocks(payload, payload)
	if !bytes.Equal(payload[WireCoefficientSize:], bytes.Repeat([]byte{coefficientPadding}, coefficientPadding)) {
		return nil, fmt.Errorf("invalid encrypted impulse response padding")
	}
	return payload[:WireCoefficientSize], nil
}

func decodeCoefficientWords(payload []byte) ([]byte, error) {
	words := make([]byte, coefficientBinarySize)
	for i := range coefficientWordCount {
		start := i * coefficientWordNibbles
		word, err := readWordNibbles(payload[start:start+coefficientWordNibbles], i)
		if err != nil {
			return nil, err
		}
		binary.LittleEndian.PutUint32(words[i*coefficientWordBytes:], word)
	}
	return words, nil
}

func wireCoefficients(words []byte) ([]byte, error) {
	if len(words) != coefficientBinarySize {
		return nil, fmt.Errorf("impulse response coefficients: need %d bytes, got %d", coefficientBinarySize, len(words))
	}
	payload := make([]byte, WireCoefficientSize)
	encodeCoefficientNibbles(payload, words)
	return payload, nil
}

func encodeCoefficientNibbles(payload, words []byte) {
	for i := range coefficientWordCount {
		word := binary.LittleEndian.Uint32(words[i*coefficientWordBytes:])
		writeWordNibbles(payload[i*coefficientWordNibbles:], word)
	}
}

func writeWordNibbles(dst []byte, word uint32) {
	for j := coefficientWordNibbles - 1; j >= 0; j-- {
		dst[j] = byte(word & maxNibble)
		word >>= nibbleBits
	}
}

func readWordNibbles(digits []byte, i int) (uint32, error) {
	var word uint32
	for _, digit := range digits {
		if digit > maxNibble {
			return 0, fmt.Errorf("invalid impulse response coefficient digit %x in word %d", digit, i)
		}
		word = word<<nibbleBits | uint32(digit)
	}
	return word, nil
}
