package adapters

import (
	"context"
	"database/sql"
	"fmt"

	"electrodocs/internal/inventario/domain"
)

type PostgresProductoRepository struct {
	db *sql.DB
}

func NewPostgresProductoRepository(db *sql.DB) *PostgresProductoRepository {
	return &PostgresProductoRepository{db: db}
}

func (r *PostgresProductoRepository) BeginTx(ctx context.Context) (*sql.Tx, error) {
	return r.db.BeginTx(ctx, nil)
}

func (r *PostgresProductoRepository) Create(ctx context.Context, tx *sql.Tx, producto *domain.Producto) error {
	query := `
		INSERT INTO products (id, company_id, codigo, nombre, precio, precio_pvp, precio_intermedio, precio_distribuidor, iva, activo)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := tx.ExecContext(ctx, query,
		producto.ID, producto.CompanyID, producto.Codigo,
		producto.Nombre, producto.Precio, producto.PrecioPVP, producto.PrecioIntermedio, producto.PrecioDistribuidor,
		producto.IVA, producto.Activo,
	)
	return err
}

func (r *PostgresProductoRepository) GetByID(ctx context.Context, id string) (*domain.Producto, error) {
	query := `SELECT id, company_id, codigo, nombre, precio, 
	          COALESCE(precio_pvp, precio), COALESCE(precio_intermedio, precio), COALESCE(precio_distribuidor, precio),
	          iva, activo, created_at, updated_at 
	          FROM products WHERE id = $1`
	
	producto := &domain.Producto{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&producto.ID, &producto.CompanyID, &producto.Codigo,
		&producto.Nombre, &producto.Precio, &producto.PrecioPVP, &producto.PrecioIntermedio, &producto.PrecioDistribuidor,
		&producto.IVA, &producto.Activo, &producto.CreatedAt, &producto.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return producto, nil
}

func (r *PostgresProductoRepository) GetByCompany(ctx context.Context, companyID string) ([]*domain.Producto, error) {
	query := `SELECT p.id, p.company_id, p.codigo, p.nombre, p.precio,
	          COALESCE(p.precio_pvp, p.precio), COALESCE(p.precio_intermedio, p.precio), COALESCE(p.precio_distribuidor, p.precio),
	          p.iva, p.activo, p.created_at, p.updated_at 
	          FROM products p WHERE p.company_id = $1 AND p.activo = true`
	
	rows, err := r.db.QueryContext(ctx, query, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var productos []*domain.Producto
	for rows.Next() {
		p := &domain.Producto{}
		err := rows.Scan(&p.ID, &p.CompanyID, &p.Codigo, &p.Nombre, &p.Precio, &p.PrecioPVP, &p.PrecioIntermedio, &p.PrecioDistribuidor, &p.IVA, &p.Activo, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}
		productos = append(productos, p)
	}
	return productos, nil
}

func (r *PostgresProductoRepository) Update(ctx context.Context, producto *domain.Producto) error {
	query := `UPDATE products SET nombre = $1, precio = $2, iva = $3, activo = $4, updated_at = NOW() 
	          WHERE id = $5`
	_, err := r.db.ExecContext(ctx, query, producto.Nombre, producto.Precio, producto.IVA, producto.Activo, producto.ID)
	return err
}

func (r *PostgresProductoRepository) UpdateFull(ctx context.Context, tx *sql.Tx, producto *domain.Producto) error {
	query := `UPDATE products SET codigo = $1, nombre = $2, precio = $3, precio_pvp = $4, 
	          precio_intermedio = $5, precio_distribuidor = $6, updated_at = NOW() WHERE id = $7`
	_, err := tx.ExecContext(ctx, query, producto.Codigo, producto.Nombre, producto.Precio,
		producto.PrecioPVP, producto.PrecioIntermedio, producto.PrecioDistribuidor, producto.ID)
	return err
}

func (r *PostgresProductoRepository) Delete(ctx context.Context, tx *sql.Tx, productoID string) error {
	query := `DELETE FROM products WHERE id = $1`
	_, err := tx.ExecContext(ctx, query, productoID)
	return err
}

// InventarioRepository
type PostgresInventarioRepository struct {
	db *sql.DB
}

func NewPostgresInventarioRepository(db *sql.DB) *PostgresInventarioRepository {
	return &PostgresInventarioRepository{db: db}
}

func (r *PostgresInventarioRepository) GetStock(ctx context.Context, productoID, sucursalID string) (*domain.Inventario, error) {
	query := `SELECT id, product_id, branch_office_id, stock_actual, stock_minimo, updated_at 
	          FROM inventory WHERE product_id = $1 AND branch_office_id = $2`
	
	inv := &domain.Inventario{}
	err := r.db.QueryRowContext(ctx, query, productoID, sucursalID).Scan(
		&inv.ID, &inv.ProductoID, &inv.SucursalID, &inv.StockActual, &inv.StockMinimo, &inv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func (r *PostgresInventarioRepository) ReducirStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, cantidad int) error {
	query := `
		UPDATE inventory 
		SET stock_actual = stock_actual - $1, updated_at = NOW()
		WHERE product_id = $2 AND branch_office_id = $3 AND stock_actual >= $1
	`
	result, err := tx.ExecContext(ctx, query, cantidad, productoID, sucursalID)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return fmt.Errorf("stock insuficiente para producto %s", productoID)
	}

	return nil
}

func (r *PostgresInventarioRepository) AumentarStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, cantidad int) error {
	query := `
		UPDATE inventory 
		SET stock_actual = stock_actual + $1, updated_at = NOW()
		WHERE product_id = $2 AND branch_office_id = $3
	`
	_, err := tx.ExecContext(ctx, query, cantidad, productoID, sucursalID)
	return err
}

func (r *PostgresInventarioRepository) CreateInventario(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, stockInicial int) error {
	query := `
		INSERT INTO inventory (id, product_id, branch_office_id, stock_actual, stock_minimo)
		VALUES (gen_random_uuid(), $1, $2, $3, 0)
	`
	_, err := tx.ExecContext(ctx, query, productoID, sucursalID, stockInicial)
	return err
}

func (r *PostgresInventarioRepository) GetStockByProducto(ctx context.Context, productoID string) (*domain.Inventario, error) {
	query := `SELECT id, product_id, branch_office_id, stock_actual, stock_minimo, updated_at 
	          FROM inventory WHERE product_id = $1 LIMIT 1`
	
	inv := &domain.Inventario{}
	err := r.db.QueryRowContext(ctx, query, productoID).Scan(
		&inv.ID, &inv.ProductoID, &inv.SucursalID, &inv.StockActual, &inv.StockMinimo, &inv.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return inv, nil
}

func (r *PostgresInventarioRepository) UpdateStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, nuevoStock int) error {
	query := `UPDATE inventory SET stock_actual = $1, updated_at = NOW() 
	          WHERE product_id = $2 AND branch_office_id = $3`
	_, err := tx.ExecContext(ctx, query, nuevoStock, productoID, sucursalID)
	return err
}

func (r *PostgresInventarioRepository) DeleteByProducto(ctx context.Context, tx *sql.Tx, productoID string) error {
	query := `DELETE FROM inventory WHERE product_id = $1`
	_, err := tx.ExecContext(ctx, query, productoID)
	return err
}
