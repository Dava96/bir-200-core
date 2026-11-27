package ir

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLoaderCoefficientEnvelope(t *testing.T) {
	words := make([]byte, 13416)
	copy(words, []byte{0xF5, 0xAE, 0xEE, 0x3C, 0xEC, 0x7E, 0x3E, 0x3D, 0x45, 0x8E, 0xA8, 0x3D, 0xEB, 0xE3, 0xBC, 0x3D})
	raw, err := encryptCoefficients(words)
	if err != nil {
		t.Fatal(err)
	}
	var got string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	const loaderPrefix = "3A3BE953688D100F25638569A44F690A7FBF7DC41989D03A6364BD7ACC561D17"
	const paddedSuffix = "9C701DA1436D90D69D4F3B3294195D1D"
	if len(got) != 53696 || !strings.HasPrefix(got, loaderPrefix) || !strings.HasSuffix(got, paddedSuffix) {
		t.Fatal("encrypted coefficients differ from the loader envelope")
	}
}

func TestCoefficientEnvelopeRequiresCompleteSlot(t *testing.T) {
	for _, size := range []int{0, coefficientBinarySize - 1, coefficientBinarySize + 1} {
		if _, err := encryptCoefficients(make([]byte, size)); err == nil {
			t.Errorf("accepted %d coefficient bytes", size)
		}
	}
}

func TestImportAndReadCoefficientWords(t *testing.T) {
	words := make([]byte, coefficientBinarySize)
	for i := range words {
		words[i] = byte(i)
	}
	s, err := NewSlotFromCoefficients("test", "test.wav", words)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Coefficients()
	if err != nil || !bytes.Equal(got, words) {
		t.Fatal("could not recover source coefficient words", err)
	}
	ciphertext, err := s.EncryptedCoefficients()
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", ciphertext[2:], "X" + ciphertext[1:], strings.Repeat("0", len(ciphertext))} {
		s[CoefficientsKey], err = json.Marshal(bad)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = s.Coefficients(); err == nil {
			t.Fatal("accepted corrupt impulse response coefficients")
		}
	}
}
