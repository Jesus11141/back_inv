package service

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"electrodocs/internal/caja/domain"
	"electrodocs/internal/caja/ports"
)

type CajaService struct {
	cajaRepo ports.CajaRepository
}

func NewCajaService(cajaRepo ports.CajaRepository) *CajaService {
	return &CajaService{cajaRepo: cajaRepo}
}

func (s *CajaService) AbrirCaja(ctx context.Context, sucursalID, cajeroID string, montoInicial float64) (*domain.Apertura, error) {
	apertura := &domain.Apertura{
		ID:           uuid.New().String(),
		SucursalID:   sucursalID,
		CajeroID:     cajeroID,
		MontoInicial: montoInicial,
		MontoActual:  montoInicial,
		Estado:       "abierta",
	}

	err := s.cajaRepo.CreateApertura(ctx, apertura)
	if err != nil {
		return nil, err
	}

	return apertura, nil
}

func (s *CajaService) GetAperturaActiva(ctx context.Context, cajeroID string) (*domain.Apertura, error) {
	return s.cajaRepo.GetAperturaActiva(ctx, cajeroID)
}

// RegistrarVenta - Usado por VentaService en transacción
func (s *CajaService) RegistrarVenta(ctx context.Context, tx *sql.Tx, aperturaID string, monto float64) error {
	return s.cajaRepo.RegistrarVenta(ctx, tx, aperturaID, monto)
}

func (s *CajaService) CerrarCaja(ctx context.Context, aperturaID string, montoEfectivo, montoTransferencias float64, numeroVentas int) error {
	montoTotal := montoEfectivo + montoTransferencias
	
	cierre := &domain.Cierre{
		ID:                  uuid.New().String(),
		AperturaID:          aperturaID,
		MontoEfectivo:       montoEfectivo,
		MontoTransferencias: montoTransferencias,
		MontoTotal:          montoTotal,
		Diferencia:          0, // Calcular diferencia real
		NumeroVentas:        numeroVentas,
	}

	if err := s.cajaRepo.CreateCierre(ctx, cierre); err != nil {
		return err
	}

	return s.cajaRepo.CerrarApertura(ctx, aperturaID)
}
