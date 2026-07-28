package decryption

import (
	"crypto"
	"crypto/x509"
	"fmt"
	"strings"

	"github.com/byron-perez/go-pkcs12"
)

// P12NativeStrategy implements DecryptionStrategy and SignerExtractor using native Go pkcs12
type P12NativeStrategy struct{}

func (p P12NativeStrategy) Decrypt(data []byte, password string) ([]byte, error) {
	return nil, fmt.Errorf("use ExtractSigner instead")
}

func (p P12NativeStrategy) ExtractSigner(data []byte, password string) (crypto.Signer, *x509.Certificate, error) {
	blocks, err := pkcs12.ToPEM(data, password)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decode pkcs12 natively (ToPEM): %w", err)
	}

	var privateKey crypto.Signer
	var cert *x509.Certificate

	for _, block := range blocks {
		if block.Type == "PRIVATE KEY" || strings.Contains(block.Type, "PRIVATE KEY") {
			if privateKey == nil {
				key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
				if err != nil {
					// Fallback to PKCS1
					key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
				}
				if err == nil {
					if signer, ok := key.(crypto.Signer); ok {
						privateKey = signer
					}
				}
			}
		} else if block.Type == "CERTIFICATE" {
			if cert == nil { // Solo tomar el primero
				parsedCert, err := x509.ParseCertificate(block.Bytes)
				if err == nil {
					cert = parsedCert
				}
			}
		}
	}

	if privateKey == nil {
		return nil, nil, fmt.Errorf("private key not found or unsupported format in pkcs12")
	}
	if cert == nil {
		return nil, nil, fmt.Errorf("certificate not found in pkcs12")
	}

	return privateKey, cert, nil
}
