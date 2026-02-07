package domain

import "time"

type Venta struct {
	ID            string
	CompanyID     string
	SucursalID    string
	CajaID        string
	CajeroID      string
	Total         float64
	MetodoPago    string
	CreatedAt     time.Time
	Items         []*DetalleVenta
}

type DetalleVenta struct {
	ID             string
	VentaID        string
	ProductoID     string
	Cantidad       int
	PrecioUnitario float64
	Subtotal       float64
}
