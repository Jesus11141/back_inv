package service

import (
	"context"
	"database/sql"
	"fmt"

	"electrodocs/internal/inventario/adapters"
	"electrodocs/internal/inventario/domain"
	"electrodocs/internal/inventario/ports"
)

type InventarioService struct {
	productoRepo   ports.ProductoRepository
	inventarioRepo ports.InventarioRepository
}

func NewInventarioService(productoRepo ports.ProductoRepository, inventarioRepo ports.InventarioRepository) *InventarioService {
	return &InventarioService{
		productoRepo:   productoRepo,
		inventarioRepo: inventarioRepo,
	}
}

func (s *InventarioService) GetProducto(ctx context.Context, id string) (*domain.Producto, error) {
	return s.productoRepo.GetByID(ctx, id)
}

func (s *InventarioService) GetProductosByCompany(ctx context.Context, companyID string) ([]*domain.Producto, error) {
	return s.productoRepo.GetByCompany(ctx, companyID)
}

func (s *InventarioService) GetAllProductos(ctx context.Context) ([]*domain.Producto, error) {
	companyID, ok := ctx.Value("company_id").(string)
	if !ok || companyID == "" {
		return nil, fmt.Errorf("company_id not found in context")
	}
	return s.productoRepo.GetByCompany(ctx, companyID)
}

func (s *InventarioService) GetStock(ctx context.Context, productoID, sucursalID string) (*domain.Inventario, error) {
	return s.inventarioRepo.GetStock(ctx, productoID, sucursalID)
}

// ReducirStock - Usado por VentaService en transacción
func (s *InventarioService) ReducirStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, cantidad int) error {
	return s.inventarioRepo.ReducirStock(ctx, tx, productoID, sucursalID, cantidad)
}

func (s *InventarioService) AumentarStock(ctx context.Context, tx *sql.Tx, productoID, sucursalID string, cantidad int) error {
	return s.inventarioRepo.AumentarStock(ctx, tx, productoID, sucursalID, cantidad)
}

func (s *InventarioService) CreateProducto(ctx context.Context, producto *domain.Producto, sucursalID string, stockInicial int) error {
	tx, err := s.productoRepo.(*adapters.PostgresProductoRepository).BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.productoRepo.Create(ctx, tx, producto); err != nil {
		return err
	}

	if err := s.inventarioRepo.CreateInventario(ctx, tx, producto.ID, sucursalID, stockInicial); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *InventarioService) GetProductosConInventario(ctx context.Context) ([]map[string]interface{}, error) {
	companyID, ok := ctx.Value("company_id").(string)
	if !ok || companyID == "" {
		return nil, fmt.Errorf("company_id not found in context")
	}
	productos, err := s.productoRepo.GetByCompany(ctx, companyID)
	if err != nil {
		return nil, err
	}

	var result []map[string]interface{}
	for _, p := range productos {
		inv, err := s.inventarioRepo.GetStockByProducto(ctx, p.ID)
		if err != nil || inv == nil {
			continue
		}

		result = append(result, map[string]interface{}{
			"id":                   p.ID,
			"codigo":               p.Codigo,
			"nombre":               p.Nombre,
			"precio":               p.Precio,
			"precio_pvp":           p.PrecioPVP,
			"precio_intermedio":    p.PrecioIntermedio,
			"precio_distribuidor":  p.PrecioDistribuidor,
			"stock":                inv.StockActual,
			"tienda":               inv.SucursalID,
		})
	}

	return result, nil
}

func (s *InventarioService) ValidateCodigoUpdate(ctx context.Context, productoID, codigo string) error {
	companyID, ok := ctx.Value("company_id").(string)
	if !ok || companyID == "" {
		return fmt.Errorf("company_id not found in context")
	}

	productos, err := s.productoRepo.GetByCompany(ctx, companyID)
	if err != nil {
		return err
	}

	for _, p := range productos {
		if p.Codigo == codigo && p.ID != productoID {
			return fmt.Errorf("el codigo de producto ya existe")
		}
	}

	return nil
}

func (s *InventarioService) UpdateProducto(ctx context.Context, producto *domain.Producto, nuevoStock int) error {
	tx, err := s.productoRepo.(*adapters.PostgresProductoRepository).BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.productoRepo.UpdateFull(ctx, tx, producto); err != nil {
		return err
	}

	if nuevoStock > 0 {
		inv, err := s.inventarioRepo.GetStockByProducto(ctx, producto.ID)
		if err == nil && inv != nil {
			if err := s.inventarioRepo.UpdateStock(ctx, tx, producto.ID, inv.SucursalID, nuevoStock); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (s *InventarioService) DeleteProducto(ctx context.Context, productoID string) error {
	tx, err := s.productoRepo.(*adapters.PostgresProductoRepository).BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Eliminar inventario primero
	if err := s.inventarioRepo.DeleteByProducto(ctx, tx, productoID); err != nil {
		return err
	}

	// Eliminar producto
	if err := s.productoRepo.Delete(ctx, tx, productoID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *InventarioService) MoverProductoEntreSucursales(ctx context.Context, productoID, fromSucursal, toSucursal string, cantidad int) error {
	tx, err := s.productoRepo.(*adapters.PostgresProductoRepository).BeginTx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Verificar stock suficiente en sucursal origen
	stockOrigen, err := s.inventarioRepo.GetStock(ctx, productoID, fromSucursal)
	if err != nil {
		return fmt.Errorf("error obteniendo stock origen: %v", err)
	}
	if stockOrigen == nil || stockOrigen.StockActual < cantidad {
		return fmt.Errorf("stock insuficiente en sucursal origen")
	}

	// Reducir stock en sucursal origen
	if err := s.inventarioRepo.ReducirStock(ctx, tx, productoID, fromSucursal, cantidad); err != nil {
		return fmt.Errorf("error reduciendo stock origen: %v", err)
	}

	// Verificar si existe inventario en sucursal destino
	stockDestino, err := s.inventarioRepo.GetStock(ctx, productoID, toSucursal)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("error verificando stock destino: %v", err)
	}

	if stockDestino == nil {
		// Crear inventario en sucursal destino
		if err := s.inventarioRepo.CreateInventario(ctx, tx, productoID, toSucursal, cantidad); err != nil {
			return fmt.Errorf("error creando inventario destino: %v", err)
		}
	} else {
		// Aumentar stock en sucursal destino
		if err := s.inventarioRepo.AumentarStock(ctx, tx, productoID, toSucursal, cantidad); err != nil {
			return fmt.Errorf("error aumentando stock destino: %v", err)
		}
	}

	return tx.Commit()
}
