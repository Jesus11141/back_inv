package ports

import (
	"context"
	"crypto"
	"crypto/x509"
)

// DocumentSigner defines the interface for signing documents
type DocumentSigner interface {
	// SignDocumentWithSigner signs a document using a crypto.Signer and certificate
	// This method allows for more efficient signing when the signer can be extracted directly
	SignDocumentWithSigner(ctx context.Context, document []byte, signer crypto.Signer, certificate *x509.Certificate) ([]byte, error)
}
