package decryption

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"fmt"

	"github.com/byron-perez/go-pkcs12"
)

type P12Strategy struct{}

func (p P12Strategy) Decrypt(data []byte, password string) ([]byte, error) {
	// Decrypt the PKCS#12 data using the provided password
	privateKey, certificate, _, err := pkcs12.DecodeChain(data, password)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt P12 file with provided password: %w", err)
	}

	// Check if we successfully got a private key
	if privateKey == nil {
		return nil, fmt.Errorf("no private key found in the P12 file")
	}

	// Marshal and encode the private key and certificate as PEM
	var pemData []byte

	// Marshal and encode the private key
	privateKeyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}

	keyBlock := &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privateKeyBytes,
	}
	pemData = append(pemData, pem.EncodeToMemory(keyBlock)...)

	// Include the certificate if available
	if certificate != nil {
		certBlock := &pem.Block{
			Type:  "CERTIFICATE",
			Bytes: certificate.Raw,
		}
		pemData = append(pemData, pem.EncodeToMemory(certBlock)...)
	}

	return pemData, nil
}

func (p P12Strategy) ExtractSigner(data []byte, password string) (crypto.Signer, *x509.Certificate, error) {
	certs, err := pkcs12.DecodeTrustStore(data, password)
	bags, _, err := pkcs12.GetSafeContents(data, []byte(password), 1, 10)
	fmt.Println(bags)
	fmt.Println(certs)
	if err == nil && len(certs) > 0 {
		// DecodeTrustStore only returns certificates, we need to extract the private key separately
		// Try using Decode which can handle multiple key bags
		privateKey, certificate, err := pkcs12.Decode(data, password)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to extract private key from P12 file: %w", err)
		}

		if privateKey == nil {
			return nil, nil, fmt.Errorf("no private key found in the P12 file")
		}

		signer, ok := privateKey.(crypto.Signer)
		if !ok {
			return nil, nil, fmt.Errorf("private key does not implement crypto.Signer")
		}

		// Use the certificate from Decode, or the first one from TrustStore if Decode didn't return one
		if certificate == nil && len(certs) > 0 {
			certificate = certs[0]
		}

		return signer, certificate, nil
	}

	// Fall back to DecodeChain for standard P12 files
	privateKey, certificate, _, err := pkcs12.DecodeChain(data, password)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to decrypt P12 file: %w", err)
	}

	if privateKey == nil {
		return nil, nil, fmt.Errorf("no private key found in the P12 file")
	}

	signer, ok := privateKey.(crypto.Signer)
	if !ok {
		return nil, nil, fmt.Errorf("private key does not implement crypto.Signer")
	}

	return signer, certificate, nil
}
