package ports

import (
	"context"
	"electrodocs/internal/signing/app/model"
)

type DocumentsRepository interface {
	Get(ctx context.Context, docLocation model.FileLocation) ([]byte, error)
}
