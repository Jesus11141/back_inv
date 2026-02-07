package ports

import (
	"context"
	"database/sql"

	"electrodocs/internal/ventas/domain"
)

type VentaRepository interface {
	Create(ctx context.Context, tx *sql.Tx, venta *domain.Venta) error
	CreateDetalle(ctx context.Context, tx *sql.Tx, detalle *domain.DetalleVenta) error
	GetByID(ctx context.Context, id string) (*domain.Venta, error)
	GetByCompany(ctx context.Context, companyID string) ([]*domain.Venta, error)
}
