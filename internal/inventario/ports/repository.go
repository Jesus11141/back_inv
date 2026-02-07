package ports

import (
	"context"
	"database/sql"

	"electrodocs/internal/inventario/domain"
)

type ProductoRepository interface {
	Create(ctx context.Context, tx *sql.Tx, producto *domain.Producto) error
	GetByID(ctx context.Context, id string) (*domain.Producto, error)
	GetByCompany(ctx context.Context, companyID string) ([]*domain.Producto, error)
	Update(ctx context.Context, producto *domain.Producto) error
	UpdateFull(ctx context.Context, tx *sql.Tx, producto *domain.Producto) error
	Delete(ctx context.Context, tx *sql.Tx, productoID string) error
}

type InventarioRepository interface {
	GetStock(ctx context.Context, productoID, sucursalID string) (*domain.Inventario, error)
	GetStockByProducto(ctx context.Context, productoID string) (*domain.Inventario, error)
	ReducirStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, cantidad int) error
	AumentarStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, cantidad int) error
	CreateInventario(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, stockInicial int) error
	UpdateStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, nuevoStock int) error
	DeleteByProducto(ctx context.Context, tx *sql.Tx, productoID string) error
}
