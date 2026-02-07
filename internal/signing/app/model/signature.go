package model

import (
	"crypto"
	"crypto/x509"
	"electrodocs/internal/signing/app/model/decryption"
	"fmt"
)

type Signature struct {
	filename           string
	signatureBytes     []byte
	password           string
	decryptionStrategy decryption.DecryptionStrategy
}

func NewSignature(signature_bytes []byte, password string, filename string) Signature {
	strategy, _ := decryption.GetDecryptionStrategy(filename)

	return Signature{
		signatureBytes:     signature_bytes,
		password:           password,
		decryptionStrategy: strategy,
		filename:           filename,
	}
}

func (s Signature) GetSignatureBytes() []byte {
	return s.signatureBytes
}

func (s Signature) GetPassword() string {
	return s.password
}

func (s Signature) Decrypt() ([]byte, error) {
	if s.decryptionStrategy == nil {
		return nil, fmt.Errorf("no decryption strategy set")
	}
	return s.decryptionStrategy.Decrypt(s.signatureBytes, s.password)
}

// GetSigner attempts to extract a crypto.Signer directly from the signature
func (s Signature) GetSigner() (crypto.Signer, *x509.Certificate, error) {
	if s.decryptionStrategy == nil {
		return nil, nil, fmt.Errorf("no decryption strategy set")
	}
	return decryption.TryExtractSigner(s.decryptionStrategy, s.signatureBytes, s.password)
}
