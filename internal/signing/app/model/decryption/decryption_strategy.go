package decryption

import (
	"crypto"
	"crypto/x509"
	"errors"
	"path/filepath"
	"strings"
)

// DecryptionStrategy defines the interface for decrypting signature files
type DecryptionStrategy interface {
	// Decrypt decrypts the signature data using the provided password
	// and returns the decrypted data
	Decrypt(data []byte, password string) ([]byte, error)
}

// SignerExtractor is an optional interface that decryption strategies can implement
// if they can directly provide a crypto.Signer
type SignerExtractor interface {
	// ExtractSigner extracts a crypto.Signer and certificate from the signature data
	ExtractSigner(data []byte, password string) (crypto.Signer, *x509.Certificate, error)
}

// GetDecryptionStrategy returns the appropriate decryption strategy based on the file extension
func GetDecryptionStrategy(filename string) (DecryptionStrategy, error) {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".p12", ".pfx":
		return &P12OpenSSLStrategy{}, nil
	// Add other file types here as you implement them
	default:
		return nil, errors.New("unsupported signature file format: " + ext)
	}
}

// TryExtractSigner attempts to extract a crypto.Signer from the given strategy and data
// Returns nil, nil, nil if the strategy doesn't implement SignerExtractor
func TryExtractSigner(strategy DecryptionStrategy, data []byte, password string) (crypto.Signer, *x509.Certificate, error) {
	if extractor, ok := strategy.(SignerExtractor); ok {
		return extractor.ExtractSigner(data, password)
	}
	return nil, nil, nil
}
