package ports

import (
	"context"
)

type SignedInvoicesRepository interface {
	Get(ctx context.Context, path string) ([]byte, error)
}
