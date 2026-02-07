package ports

import (
	"context"
	"electrodocs/internal/signing/app/model"
)

type SignedDocumentsRepository interface {
	Store(ctx context.Context, signedFile model.SignedFile, data []byte) error
	Get(ctx context.Context, location model.SignedFileLocation) ([]byte, error)
}
