package domain

import "time"

type Apertura struct {
	ID            string
	SucursalID    string
	CajeroID      string
	MontoInicial  float64
	MontoActual   float64
	Estado        string // "abierta", "cerrada"
	FechaApertura time.Time
}

type Cierre struct {
	ID                  string
	AperturaID          string
	MontoEfectivo       float64
	MontoTransferencias float64
	MontoTotal          float64
	Diferencia          float64
	NumeroVentas        int
	FechaCierre         time.Time
}
