package adapters

import (
	"context"
	"database/sql"
	"fmt"

	"electrodocs/internal/caja/domain"
)

type PostgresCajaRepository struct {
	db *sql.DB
}

func NewPostgresCajaRepository(db *sql.DB) *PostgresCajaRepository {
	return &PostgresCajaRepository{db: db}
}

func (r *PostgresCajaRepository) CreateApertura(ctx context.Context, apertura *domain.Apertura) error {
	query := `
		INSERT INTO cash_register_openings (id, branch_office_id, cajero_id, monto_inicial, monto_actual, estado)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.db.ExecContext(ctx, query,
		apertura.ID, apertura.SucursalID, apertura.CajeroID,
		apertura.MontoInicial, apertura.MontoInicial, "abierta",
	)
	return err
}

func (r *PostgresCajaRepository) GetAperturaActiva(ctx context.Context, cajeroID string) (*domain.Apertura, error) {
	query := `
		SELECT id, branch_office_id, cajero_id, monto_inicial, monto_actual, estado, fecha_apertura
		FROM cash_register_openings
		WHERE cajero_id = $1 AND estado = 'abierta'
		LIMIT 1
	`
	
	apertura := &domain.Apertura{}
	err := r.db.QueryRowContext(ctx, query, cajeroID).Scan(
		&apertura.ID, &apertura.SucursalID, &apertura.CajeroID,
		&apertura.MontoInicial, &apertura.MontoActual, &apertura.Estado, &apertura.FechaApertura,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no hay caja abierta para cajero %s", cajeroID)
	}
	if err != nil {
		return nil, err
	}
	return apertura, nil
}

func (r *PostgresCajaRepository) RegistrarVenta(ctx context.Context, tx *sql.Tx, aperturaID string, monto float64) error {
	query := `
		UPDATE cash_register_openings
		SET monto_actual = monto_actual + $1
		WHERE id = $2
	`
	_, err := tx.ExecContext(ctx, query, monto, aperturaID)
	return err
}

func (r *PostgresCajaRepository) CreateCierre(ctx context.Context, cierre *domain.Cierre) error {
	query := `
		INSERT INTO cash_register_closures 
		(id, opening_id, monto_efectivo, monto_transferencias, monto_total, diferencia, numero_ventas)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(ctx, query,
		cierre.ID, cierre.AperturaID, cierre.MontoEfectivo,
		cierre.MontoTransferencias, cierre.MontoTotal, cierre.Diferencia, cierre.NumeroVentas,
	)
	return err
}

func (r *PostgresCajaRepository) CerrarApertura(ctx context.Context, aperturaID string) error {
	query := `UPDATE cash_register_openings SET estado = 'cerrada' WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, aperturaID)
	return err
}
