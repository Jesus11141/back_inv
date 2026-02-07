package ports

import (
	"context"
	"electrodocs/internal/notification/app/model"
)

type GovernmentResponsesRepository interface {
	Store(ctx context.Context, location model.GovernmentResponse, data []byte) (bool, error)
}
