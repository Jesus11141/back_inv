package adapters

import "encoding/xml"

// Factura represents the root element of an electronic invoice.
type Factura struct {
	XMLName        xml.Name         `xml:"factura"`
	ID             string           `xml:"id,attr"`
	Version        string           `xml:"version,attr"`
	InfoTributaria InfoTributaria   `xml:"infoTributaria"`
	InfoFactura    InfoFactura      `xml:"infoFactura"`
	Detalles       []Detalle        `xml:"detalles>detalle"`
	InfoAdicional  *InfoAdicional   `xml:"infoAdicional,omitempty"`
}

// InfoTributaria contains the tax information common to all documents.
type InfoTributaria struct {
	Ambiente        string `xml:"ambiente"`
	TipoEmision     string `xml:"tipoEmision"`
	RazonSocial     string `xml:"razonSocial"`
	NombreComercial string `xml:"nombreComercial,omitempty"`
	Ruc             string `xml:"ruc"`
	ClaveAcceso     string `xml:"claveAcceso"`
	CodDoc          string `xml:"codDoc"`
	Estab           string `xml:"estab"`
	PtoEmi          string `xml:"ptoEmi"`
	Secuencial      string `xml:"secuencial"`
	DirMatriz       string `xml:"dirMatriz"`
}

// InfoFactura contains the specific information for an invoice.
type InfoFactura struct {
	FechaEmision                string          `xml:"fechaEmision"`
	DirEstablecimiento          string          `xml:"dirEstablecimiento"`
	ContribuyenteEspecial       string          `xml:"contribuyenteEspecial,omitempty"`
	ObligadoContabilidad        string          `xml:"obligadoContabilidad"`
	TipoIdentificacionComprador string          `xml:"tipoIdentificacionComprador"`
	RazonSocialComprador        string          `xml:"razonSocialComprador"`
	IdentificacionComprador     string          `xml:"identificacionComprador"`
	TotalSinImpuestos           string          `xml:"totalSinImpuestos"`
	TotalDescuento              string          `xml:"totalDescuento"`
	TotalConImpuestos           []TotalImpuesto `xml:"totalConImpuestos>totalImpuesto"`
	Propina                     string          `xml:"propina"`
	ImporteTotal                string          `xml:"importeTotal"`
	Moneda                      string          `xml:"moneda"`
	Pagos                       []Pago          `xml:"pagos>pago"` // NEW: Add this field
}

// TotalImpuesto summarizes taxes for the entire invoice.
type TotalImpuesto struct {
	Codigo           string `xml:"codigo"`
	CodigoPorcentaje string `xml:"codigoPorcentaje"`
	BaseImponible    string `xml:"baseImponible"`
	Valor            string `xml:"valor"`
}

// Detalle represents an item in the invoice.
type Detalle struct {
	CodigoPrincipal        string     `xml:"codigoPrincipal"`
	CodigoAuxiliar         string     `xml:"codigoAuxiliar,omitempty"`
	Descripcion            string     `xml:"descripcion"`
	Cantidad               string     `xml:"cantidad"`
	PrecioUnitario         string     `xml:"precioUnitario"`
	Descuento              string     `xml:"descuento"`
	PrecioTotalSinImpuesto string     `xml:"precioTotalSinImpuesto"`
	Impuestos              []Impuesto `xml:"impuestos>impuesto"`
}

// Impuesto defines the tax for a single detail item.
type Impuesto struct {
	Codigo           string `xml:"codigo"`
	CodigoPorcentaje string `xml:"codigoPorcentaje"`
	Tarifa           string `xml:"tarifa"`
	BaseImponible    string `xml:"baseImponible"`
	Valor            string `xml:"valor"`
}

// CampoAdicional is for additional custom fields in the infoAdicional section.
type CampoAdicional struct {
	XMLName xml.Name `xml:"campoAdicional"`
	Nombre  string   `xml:"nombre,attr"`
	Value   string   `xml:",chardata"`
}

// Add these new structs for the pagos section
type InfoAdicional struct {
	CampoAdicional []CampoAdicional `xml:"campoAdicional"`
}

type Pago struct {
	FormaPago string `xml:"formaPago"`
	Total     string `xml:"total"`
}
