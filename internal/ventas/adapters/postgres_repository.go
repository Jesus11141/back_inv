package adapters

import (
	"context"
	"database/sql"

	"electrodocs/internal/ventas/domain"
)

type PostgresVentaRepository struct {
	db *sql.DB
}

func NewPostgresVentaRepository(db *sql.DB) *PostgresVentaRepository {
	return &PostgresVentaRepository{db: db}
}

func (r *PostgresVentaRepository) Create(ctx context.Context, tx *sql.Tx, venta *domain.Venta) error {
	query := `
		INSERT INTO sales (id, company_id, branch_office_id, cash_opening_id, cajero_id, total, metodo_pago)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := tx.ExecContext(ctx, query,
		venta.ID, venta.CompanyID, venta.SucursalID,
		venta.CajaID, venta.CajeroID, venta.Total, venta.MetodoPago,
	)
	return err
}

func (r *PostgresVentaRepository) CreateDetalle(ctx context.Context, tx *sql.Tx, detalle *domain.DetalleVenta) error {
	query := `
		INSERT INTO sale_details (id, sale_id, product_id, cantidad, precio_unitario, subtotal)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := tx.ExecContext(ctx, query,
		detalle.ID, detalle.VentaID, detalle.ProductoID,
		detalle.Cantidad, detalle.PrecioUnitario, detalle.Subtotal,
	)
	return err
}

func (r *PostgresVentaRepository) GetByID(ctx context.Context, id string) (*domain.Venta, error) {
	query := `
		SELECT id, company_id, branch_office_id, cash_opening_id, cajero_id, total, metodo_pago, created_at
		FROM sales WHERE id = $1
	`
	
	venta := &domain.Venta{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&venta.ID, &venta.CompanyID, &venta.SucursalID,
		&venta.CajaID, &venta.CajeroID, &venta.Total, &venta.MetodoPago, &venta.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return venta, nil
}

func (r *PostgresVentaRepository) GetByCompany(ctx context.Context, companyID string) ([]*domain.Venta, error) {
	query := `
		SELECT id, company_id, branch_office_id, cash_opening_id, cajero_id, total, metodo_pago, created_at
		FROM sales WHERE company_id = $1 ORDER BY created_at DESC
	`
	
	rows, err := r.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ventas []*domain.Venta
	for rows.Next() {
		v := &domain.Venta{}
		err := rows.Scan(&v.ID, &v.CompanyID, &v.SucursalID, &v.CajaID, &v.CajeroID, &v.Total, &v.MetodoPago, &v.CreatedAt)
		if err != nil {
			return nil, err
		}
		ventas = append(ventas, v)
	}
	return ventas, nil
}
