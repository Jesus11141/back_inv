package ports

import (
	"context"
	"electrodocs/internal/signing/app/model"
)

type SignaturesRepository interface {
	Get(ctx context.Context, signature model.SignatureLocation) ([]byte, error)
}
