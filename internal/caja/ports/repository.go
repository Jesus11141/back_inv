package ports

import (
	"context"
	"database/sql"

	"electrodocs/internal/caja/domain"
)

type CajaRepository interface {
	CreateApertura(ctx context.Context, apertura *domain.Apertura) error
	GetAperturaActiva(ctx context.Context, cajeroID string) (*domain.Apertura, error)
	RegistrarVenta(ctx context.Context, tx *sql.Tx, aperturaID string, monto float64) error
	CreateCierre(ctx context.Context, cierre *domain.Cierre) error
	CerrarApertura(ctx context.Context, aperturaID string) error
}
