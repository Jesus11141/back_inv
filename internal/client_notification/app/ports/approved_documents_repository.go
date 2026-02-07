package ports

import (
	"context"
	"electrodocs/internal/client_notification/app/model"
)

type ApprovedDocumentsRepository interface {
	Get(ctx context.Context, location model.FileLocation) ([]byte, error)
}
