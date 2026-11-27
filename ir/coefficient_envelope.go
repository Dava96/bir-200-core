package ir

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	coefficientWordCount   = 3354
	coefficientWordBytes   = 4
	coefficientWordNibbles = 2 * coefficientWordBytes
	coefficientBinarySize  = coefficientWordCount * coefficientWordBytes
	WireCoefficientSize    = coefficientWordCount * coefficientWordNibbles
	coefficientPadding     = aes.BlockSize - WireCoefficientSize%aes.BlockSize
	coefficientKey         = "\xf7\x98\x63\xc9\x53\x0d\x56\x9c\xe2\xba\xa8\x98\x7e\xd4\x75\x04"
	coefficientIV          = "\xd0\x65\x49\x7b\x06\xbe\x5c\x52\xa8\x5f\x5b\xd6\xea\xd6\x59\x37"
)

func wireCoefficients(words []byte) ([]byte, error) {
	if len(words) != coefficientBinarySize {
		return nil, fmt.Errorf("IR coefficients: need %d bytes, got %d", coefficientBinarySize, len(words))
	}

	payload := make([]byte, WireCoefficientSize, WireCoefficientSize+coefficientPadding)
	for i := range coefficientWordCount {
		word := binary.LittleEndian.Uint32(words[i*coefficientWordBytes:])
		for j := coefficientWordNibbles - 1; j >= 0; j-- {
			payload[i*coefficientWordNibbles+j] = byte(word & maxNibble)
			word >>= nibbleBits
		}
	}
	return payload, nil
}

func encryptCoefficients(words []byte) (string, error) {
	payload, err := wireCoefficients(words)
	if err != nil {
		return "", err
	}
	payload = payload[:WireCoefficientSize+coefficientPadding]
	for i := WireCoefficientSize; i < len(payload); i++ {
		payload[i] = coefficientPadding
	}
	block, err := aes.NewCipher([]byte(coefficientKey))
	if err != nil {
		return "", err
	}
	cipher.NewCBCEncrypter(block, []byte(coefficientIV)).CryptBlocks(payload, payload)
	return strings.ToUpper(hex.EncodeToString(payload)), nil
}

func (s Slot) Coefficients() ([]byte, error) {
	encoded, err := s.EncryptedCoefficients()
	if err != nil {
		return nil, err
	}
	if len(encoded) != hex.EncodedLen(WireCoefficientSize+coefficientPadding) {
		return nil, fmt.Errorf("invalid encrypted IR payload length %d", len(encoded))
	}
	payload, err := hex.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("invalid encrypted IR payload: %w", err)
	}
	block, err := aes.NewCipher([]byte(coefficientKey))
	if err != nil {
		return nil, err
	}
	cipher.NewCBCDecrypter(block, []byte(coefficientIV)).CryptBlocks(payload, payload)
	if !bytes.Equal(payload[WireCoefficientSize:], bytes.Repeat([]byte{coefficientPadding}, coefficientPadding)) {
		return nil, fmt.Errorf("invalid encrypted IR padding")
	}
	words := make([]byte, coefficientBinarySize)
	for i := range coefficientWordCount {
		var word uint32
		start := i * coefficientWordNibbles
		for _, digit := range payload[start : start+coefficientWordNibbles] {
			if digit > maxNibble {
				return nil, fmt.Errorf("invalid IR coefficient digit %x in word %d", digit, i)
			}
			word = word<<nibbleBits | uint32(digit)
		}
		binary.LittleEndian.PutUint32(words[i*coefficientWordBytes:], word)
	}
	return words, nil
}
