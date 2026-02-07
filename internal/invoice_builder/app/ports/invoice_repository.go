package ports

import (
	"context"
	"electrodocs/internal/invoice_builder/app/model"
)

// InvoiceRepository defines the persistence port for invoice data.
type InvoiceRepository interface {
	Save(ctx context.Context, invoice *model.Invoice) error
}
