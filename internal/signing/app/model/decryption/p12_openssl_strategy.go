package decryption

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"time"
)

// P12OpenSSLStrategy implements DecryptionStrategy and SignerExtractor using OpenSSL
type P12OpenSSLStrategy struct{}

// Decrypt decrypts the P12 data and returns PEM-encoded private key and certificate
func (p P12OpenSSLStrategy) Decrypt(data []byte, password string) ([]byte, error) {
	return opensslExtractPEM(data, password)
}

// ExtractSigner extracts a crypto.Signer and certificate from P12 data using OpenSSL
// For multi-key P12 files (like Ecuador's BCE certificates), it attempts to find the signing key
func (p P12OpenSSLStrategy) ExtractSigner(data []byte, password string) (crypto.Signer, *x509.Certificate, error) {
	return opensslExtractSigner(data, password)
}

// opensslExtractPEM extracts private key + certificate as PEM using OpenSSL
func opensslExtractPEM(p12Data []byte, password string) ([]byte, error) {
	tmpPath, err := writeTempP12File(p12Data)
	if err != nil {
		return nil, fmt.Errorf("failed to create temporary P12 file: %w", err)
	}
	defer cleanupTempFile(tmpPath)

	// Extract all private keys (unencrypted)
	keyPEM, err := executeOpenSSLWithLegacy(tmpPath, password,
		"pkcs12", "-in", tmpPath, "-nocerts", "-nodes", "-passin", "stdin")
	if err != nil {
		return nil, fmt.Errorf("failed to extract private key: %w", err)
	}

	// Extract all certificates
	certPEM, err := executeOpenSSLWithLegacy(tmpPath, password,
		"pkcs12", "-in", tmpPath, "-nokeys", "-passin", "stdin")
	if err != nil {
		return nil, fmt.Errorf("failed to extract certificate: %w", err)
	}

	return append(keyPEM, certPEM...), nil
}

// opensslExtractSigner extracts a crypto.Signer + *x509.Certificate using OpenSSL
// Handles multi-key P12 files by attempting to find the signing key and its certificate
func opensslExtractSigner(p12Data []byte, password string) (crypto.Signer, *x509.Certificate, error) {
	tmpPath, err := writeTempP12File(p12Data)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create temporary P12 file: %w", err)
	}
	defer cleanupTempFile(tmpPath)

	// Extract all private keys PEM
	keyPEM, err := executeOpenSSLWithLegacy(tmpPath, password,
		"pkcs12", "-in", tmpPath, "-nocerts", "-nodes", "-passin", "stdin")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to extract private keys: %w", err)
	}

	// Extract all certificates PEM (including CA chain)
	certPEM, err := executeOpenSSLWithLegacy(tmpPath, password,
		"pkcs12", "-in", tmpPath, "-nokeys", "-passin", "stdin")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to extract certificates: %w", err)
	}

	// Parse all private keys
	signers, err := parseAllPrivateKeys(keyPEM)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse private keys: %w", err)
	}

	if len(signers) == 0 {
		return nil, nil, fmt.Errorf("no private keys found in P12 file")
	}

	// Parse all certificates
	certs, err := parseAllCertificates(certPEM)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse certificates: %w", err)
	}

	if len(certs) == 0 {
		return nil, nil, fmt.Errorf("no certificates found in P12 file")
	}

	// Try to find matching key-certificate pair
	// For Ecuador BCE certificates, look for the signing key by checking key usage
	signer, cert, err := findSigningKeyAndCert(signers, certs)
	if err != nil {
		// Fallback: use first key-cert pair if we can't determine the signing key
		return signers[0], certs[0], nil
	}

	return signer, cert, nil
}

// findSigningKeyAndCert attempts to match private keys with their certificates
// and identify the signing key based on certificate key usage
func findSigningKeyAndCert(signers []crypto.Signer, certs []*x509.Certificate) (crypto.Signer, *x509.Certificate, error) {
	// Strategy 1: Find certificate with NonRepudiation (ContentCommitment) usage
	// This is the standard flag for digital signatures in qualified signatures
	fmt.Println("\n--- Strategy 1: Looking for NonRepudiation usage ---")
	for i, cert := range certs {
		if cert.IsCA {
			continue
		}

		// NonRepudiation (also called ContentCommitment) is specifically for digital signatures
		if cert.KeyUsage&x509.KeyUsageContentCommitment != 0 {
			fmt.Printf("✅ Found cert with NonRepudiation at index %d\n", i)

			for j, signer := range signers {
				if keysMatch(signer, cert) {
					fmt.Printf("✅ Matched with private key %d\n", j)
					fmt.Println("=== END FINDING SIGNING KEY ===")
					return signer, cert, nil
				}
			}
		}
	}

	// Strategy 2: Find certificate with DigitalSignature but NOT KeyEncipherment
	// Signing certs typically have DigitalSignature only
	// Encryption certs have both DigitalSignature AND KeyEncipherment
	fmt.Println("\n--- Strategy 2: Looking for DigitalSignature without KeyEncipherment ---")
	for i, cert := range certs {
		if cert.IsCA {
			continue
		}

		hasDigitalSignature := cert.KeyUsage&x509.KeyUsageDigitalSignature != 0
		hasKeyEncipherment := cert.KeyUsage&x509.KeyUsageKeyEncipherment != 0

		// Signing certificate: has DigitalSignature but NOT KeyEncipherment
		if hasDigitalSignature && !hasKeyEncipherment {
			fmt.Printf("✅ Found signing cert at index %d (DigitalSignature only)\n", i)

			for j, signer := range signers {
				if keysMatch(signer, cert) {
					fmt.Printf("✅ Matched with private key %d\n", j)
					fmt.Println("=== END FINDING SIGNING KEY ===")
					return signer, cert, nil
				}
			}
		}
	}

	// Strategy 3: Find valid non-CA certificate with DigitalSignature and latest expiration
	// Among multiple valid certs, choose the one that expires last (most recent)
	fmt.Println("\n--- Strategy 3: Looking for latest valid cert with DigitalSignature ---")

	type certCandidate struct {
		cert  *x509.Certificate
		index int
	}

	var candidates []certCandidate
	now := time.Now()

	for i, cert := range certs {
		if cert.IsCA {
			continue
		}

		// Must be currently valid
		if now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
			fmt.Printf("Cert %d: Skipping - not currently valid\n", i)
			continue
		}

		// Must have DigitalSignature usage
		if cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
			fmt.Printf("Cert %d: Skipping - no DigitalSignature usage\n", i)
			continue
		}

		candidates = append(candidates, certCandidate{cert: cert, index: i})
	}

	// Sort candidates by expiration date (latest first)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].cert.NotAfter.After(candidates[j].cert.NotAfter)
	})

	// Try each candidate in order
	for _, candidate := range candidates {
		fmt.Printf("Trying cert %d (expires: %s)\n",
			candidate.index, candidate.cert.NotAfter.Format("02/01/2006"))

		for j, signer := range signers {
			if keysMatch(signer, candidate.cert) {
				fmt.Printf("✅ Matched with private key %d\n", j)
				fmt.Println("=== END FINDING SIGNING KEY ===")
				return signer, candidate.cert, nil
			}
		}
	}

	fmt.Println("=== END FINDING SIGNING KEY - FAILED ===")
	return nil, nil, fmt.Errorf("could not find matching signing key and certificate")
}

// keysMatch checks if a private key matches a certificate's public key
func keysMatch(signer crypto.Signer, cert *x509.Certificate) bool {
	signerPub := signer.Public()

	// Compare public keys based on type
	switch pub := signerPub.(type) {
	case *rsa.PublicKey:
		certPub, ok := cert.PublicKey.(*rsa.PublicKey)
		if !ok {
			return false
		}
		return pub.N.Cmp(certPub.N) == 0 && pub.E == certPub.E
	// Add other key types if needed (ECDSA, etc.)
	default:
		return false
	}
}

// parseAllPrivateKeys parses all PEM-encoded private keys from the data
func parseAllPrivateKeys(pemData []byte) ([]crypto.Signer, error) {
	var signers []crypto.Signer
	rest := pemData

	for {
		block, remaining := pem.Decode(rest)
		if block == nil {
			break
		}
		rest = remaining

		// Skip non-private-key blocks
		if block.Type != "PRIVATE KEY" && block.Type != "RSA PRIVATE KEY" {
			continue
		}

		// Try PKCS#8 format first
		privateKey, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			// Fallback to PKCS#1 (RSA only)
			privateKey, err = x509.ParsePKCS1PrivateKey(block.Bytes)
			if err != nil {
				continue // Skip this key if we can't parse it
			}
		}

		signer, ok := privateKey.(crypto.Signer)
		if !ok {
			// RSA keys need explicit type assertion
			if rsaKey, ok := privateKey.(*rsa.PrivateKey); ok {
				signer = rsaKey
			} else {
				continue
			}
		}

		signers = append(signers, signer)
	}

	if len(signers) == 0 {
		return nil, fmt.Errorf("no valid private keys found")
	}

	return signers, nil
}

// parseAllCertificates parses all PEM-encoded certificates from the data
func parseAllCertificates(pemData []byte) ([]*x509.Certificate, error) {
	var certs []*x509.Certificate
	rest := pemData

	for {
		block, remaining := pem.Decode(rest)
		if block == nil {
			break
		}
		rest = remaining

		// Skip non-certificate blocks
		if block.Type != "CERTIFICATE" {
			continue
		}

		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue // Skip this cert if we can't parse it
		}

		certs = append(certs, cert)
	}

	if len(certs) == 0 {
		return nil, fmt.Errorf("no valid certificates found")
	}

	return certs, nil
}

// writeTempP12File writes the raw PKCS#12 bytes to a secure temporary file
func writeTempP12File(data []byte) (string, error) {
	tmpFile, err := os.CreateTemp("", "p12-*.p12")
	if err != nil {
		return "", err
	}

	// Set restrictive permissions (owner read/write only)
	if err = tmpFile.Chmod(0600); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return "", err
	}

	if _, err = tmpFile.Write(data); err != nil {
		tmpFile.Close()
		os.Remove(tmpFile.Name())
		return "", err
	}

	if err = tmpFile.Close(); err != nil {
		os.Remove(tmpFile.Name())
		return "", err
	}

	return tmpFile.Name(), nil
}

// cleanupTempFile removes the temporary file (best-effort)
func cleanupTempFile(path string) {
	os.Remove(path)
}

// executeOpenSSLWithLegacy runs openssl with legacy provider enabled for old encryption algorithms
// Optimized for Docker container environments
func executeOpenSSLWithLegacy(p12Path, password string, args ...string) ([]byte, error) {
	// Build command without legacy flag
	var allArgs []string

	if len(args) > 0 {
		allArgs = args
	} else {
		return nil, fmt.Errorf("no openssl subcommand provided")
	}

	opensslPath := "openssl"
	if _, err := exec.LookPath(opensslPath); err != nil {
		if _, err := os.Stat("C:\\Program Files\\Git\\usr\\bin\\openssl.exe"); err == nil {
			opensslPath = "C:\\Program Files\\Git\\usr\\bin\\openssl.exe"
		}
	}

	cmd := exec.Command(opensslPath, allArgs...)
	cmd.Stdin = bytes.NewReader([]byte(password))

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		// Try again with -legacy flag for older algorithms (like RC2-40-CBC in Ecuador signatures)
		legacyArgs := append(allArgs, "-legacy")
		
		cmdLegacy := exec.Command(opensslPath, legacyArgs...)
		cmdLegacy.Stdin = bytes.NewReader([]byte(password))
		
		var stdoutLegacy, stderrLegacy bytes.Buffer
		cmdLegacy.Stdout = &stdoutLegacy
		cmdLegacy.Stderr = &stderrLegacy
		
		if errLegacy := cmdLegacy.Run(); errLegacy != nil {
			return nil, fmt.Errorf("openssl command failed (normal and legacy): %v | normal stderr: %s | legacy stderr: %s", errLegacy, stderr.String(), stderrLegacy.String())
		}
		
		return stdoutLegacy.Bytes(), nil
	}

	return stdout.Bytes(), nil
}
