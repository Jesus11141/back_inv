package ports

import (
	"context"
	"electrodocs/internal/signing/app/model"
)

// SigningAuditLogger defines the contract for audit logging of signing operations
type SigningAuditLogger interface {
	// LogSigningAttempt logs when a signing process starts
	LogSigningAttempt(ctx context.Context, request model.SigningRequest) error

	// LogSigningSuccess logs when a signing process completes successfully
	LogSigningSuccess(ctx context.Context, request model.SigningRequest, signedFile model.SignedFile) error

	// LogSigningFailure logs when a signing process fails
	LogSigningFailure(ctx context.Context, request model.SigningRequest, err error) error
}
