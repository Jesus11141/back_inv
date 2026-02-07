package service

import (
	"context"
	"electrodocs/internal/signing/app/model"
	"electrodocs/internal/signing/app/ports"
	"fmt"
	"path/filepath"
)

type SigningService struct {
	documentsRepo  ports.DocumentsRepository
	signatureRepo  ports.SignaturesRepository
	signedDocRepo  ports.SignedDocumentsRepository
	documentSigner ports.DocumentSigner
}

func NewSigningService(
	fileRepo ports.DocumentsRepository,
	signatureRepo ports.SignaturesRepository,
	signedDocRepo ports.SignedDocumentsRepository,
	documentSigner ports.DocumentSigner,
) *SigningService {
	return &SigningService{
		documentsRepo:  fileRepo,
		signatureRepo:  signatureRepo,
		signedDocRepo:  signedDocRepo,
		documentSigner: documentSigner,
	}
}

// SignFile digitally signs a document using the provided signature credentials.
// It fetches the document and signature data, applies the digital signature using
// an appropriate signer based on the file type, and saves the signed document to
// the specified location.
//
// Parameters:
//   - ctx: The context for managing request lifecycle, cancellation, and deadlines.
//   - request: A SigningRequest containing the file to sign, signature credentials,
//     file type, and destination location for the signed file.
//
// Returns:
//   - error: An error if any step fails (fetching file, fetching signature, finding
//     signer, signing document, or saving signed file), nil otherwise.
func (s *SigningService) SignFile(ctx context.Context, signingReq model.SigningRequest) error {
	// Fetch the document to sign
	docLocation := signingReq.GetFileToSign()
	docData, fetchDocErr := s.documentsRepo.Get(ctx, docLocation)
	if fetchDocErr != nil {
		return fmt.Errorf("failed to fetch file: %w", fetchDocErr)
	}

	// Fetch the signature file
	signatureLocation := signingReq.GetSignature()
	signatureBytes, fetchSignatureErr := s.signatureRepo.Get(ctx, signatureLocation)
	if fetchSignatureErr != nil {
		return fmt.Errorf("failed to fetch signature: %w", fetchSignatureErr)
	}

	// Create signature model
	signaturePath := signatureLocation.Path()
	signatureFilename := filepath.Base(signaturePath)
	signature := model.NewSignature(
		signatureBytes,
		signatureLocation.Password(),
		signatureFilename,
	)

	// Sign the document
	var signedData []byte
	var signFileErr error

	// Try to use the direct signer extraction if available
	cryptoSigner, certificate, extractErr := signature.GetSigner()

	if extractErr != nil {
		return fmt.Errorf("failed to extract signer for signature: %w", extractErr)
	}

	if cryptoSigner != nil {
		signedData, signFileErr = s.documentSigner.SignDocumentWithSigner(
			ctx,
			docData,
			cryptoSigner,
			certificate,
		)
	}

	if signFileErr != nil {
		return fmt.Errorf("failed to sign file: %w", signFileErr)
	}

	// Create and save the signed file
	signedFile := model.NewSignedFile(
		signingReq.GetSignedFileLocation(),
		signingReq.GetFileType(),
	)

	saveSignedFileErr := s.signedDocRepo.Store(ctx, signedFile, signedData)
	if saveSignedFileErr != nil {
		return fmt.Errorf("failed to save signed file: %w", saveSignedFileErr)
	}

	return nil
}
