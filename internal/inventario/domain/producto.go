package domain

import "time"

type Producto struct {
	ID                  string
	CompanyID           string
	Codigo              string
	Nombre              string
	Precio              float64
	PrecioPVP           float64
	PrecioIntermedio    float64
	PrecioDistribuidor  float64
	IVA                 bool
	Activo              bool
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

type Inventario struct {
	ID             string
	ProductoID     string
	SucursalID     string
	StockActual    int
	StockMinimo    int
	UpdatedAt      time.Time
}
