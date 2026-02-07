package ports

import (
	"context"
	"electrodocs/internal/invoice_builder/app/model"
)

// InvoiceBuilder defines the strategy interface for building invoices in different formats
type InvoiceBuilder interface {
	Build(ctx context.Context, invoice *model.Invoice) ([]byte, error)
	GetFormat() OutputFormat
}
