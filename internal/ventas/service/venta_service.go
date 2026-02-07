package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"electrodocs/internal/ventas/domain"
	"electrodocs/internal/ventas/ports"
	inventarioPorts "electrodocs/internal/inventario/ports"
	cajaPorts "electrodocs/internal/caja/ports"
)

type VentaService struct {
	ventaRepo       ports.VentaRepository
	inventarioRepo  inventarioPorts.InventarioRepository
	cajaRepo        cajaPorts.CajaRepository
	db              *sql.DB
}

func NewVentaService(
	ventaRepo ports.VentaRepository,
	inventarioRepo inventarioPorts.InventarioRepository,
	cajaRepo cajaPorts.CajaRepository,
	db *sql.DB,
) *VentaService {
	return &VentaService{
		ventaRepo:      ventaRepo,
		inventarioRepo: inventarioRepo,
		cajaRepo:       cajaRepo,
		db:             db,
	}
}

type RealizarVentaRequest struct {
	CompanyID  string
	SucursalID string
	CajeroID   string
	MetodoPago string
	Items      []ItemVenta
}

type ItemVenta struct {
	ProductoID     string
	Cantidad       int
	PrecioUnitario float64
}

// RealizarVenta - Transacción ACID completa
func (s *VentaService) RealizarVenta(ctx context.Context, req *RealizarVentaRequest) (*domain.Venta, error) {
	// 1. Iniciar transacción
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("error iniciando transacción: %w", err)
	}
	defer tx.Rollback()

	// 2. Verificar caja abierta
	cajaAbierta, err := s.cajaRepo.GetAperturaActiva(ctx, req.CajeroID)
	if err != nil {
		return nil, fmt.Errorf("caja no abierta: %w", err)
	}

	// 3. Calcular total y reducir stock
	var total float64
	var detalles []*domain.DetalleVenta

	for _, item := range req.Items {
		// Reducir stock (acceso directo al repositorio)
		err = s.inventarioRepo.ReducirStock(ctx, tx, item.ProductoID, req.SucursalID, item.Cantidad)
		if err != nil {
			return nil, fmt.Errorf("error reduciendo stock: %w", err)
		}

		subtotal := float64(item.Cantidad) * item.PrecioUnitario
		total += subtotal

		detalles = append(detalles, &domain.DetalleVenta{
			ID:             uuid.New().String(),
			ProductoID:     item.ProductoID,
			Cantidad:       item.Cantidad,
			PrecioUnitario: item.PrecioUnitario,
			Subtotal:       subtotal,
		})
	}

	// 4. Crear venta
	venta := &domain.Venta{
		ID:         uuid.New().String(),
		CompanyID:  req.CompanyID,
		SucursalID: req.SucursalID,
		CajaID:     cajaAbierta.ID,
		CajeroID:   req.CajeroID,
		Total:      total,
		MetodoPago: req.MetodoPago,
		Items:      detalles,
	}

	err = s.ventaRepo.Create(ctx, tx, venta)
	if err != nil {
		return nil, fmt.Errorf("error creando venta: %w", err)
	}

	// 5. Crear detalles
	for _, detalle := range detalles {
		detalle.VentaID = venta.ID
		err = s.ventaRepo.CreateDetalle(ctx, tx, detalle)
		if err != nil {
			return nil, fmt.Errorf("error creando detalle: %w", err)
		}
	}

	// 6. Actualizar caja (acceso directo al repositorio)
	err = s.cajaRepo.RegistrarVenta(ctx, tx, cajaAbierta.ID, total)
	if err != nil {
		return nil, fmt.Errorf("error actualizando caja: %w", err)
	}

	// 7. Commit
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("error confirmando transacción: %w", err)
	}

	return venta, nil
}

func (s *VentaService) GetVenta(ctx context.Context, id string) (*domain.Venta, error) {
	return s.ventaRepo.GetByID(ctx, id)
}

func (s *VentaService) GetVentasByCompany(ctx context.Context, companyID string) ([]*domain.Venta, error) {
	return s.ventaRepo.GetByCompany(ctx, companyID)
}
