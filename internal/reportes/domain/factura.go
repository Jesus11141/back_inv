package domain

import "time"

type Factura struct {
	ID                     string    `json:"id"`
	CompanyID              string    `json:"company_id"`
	ClienteIdentificacion  string    `json:"cliente_identificacion"`
	ClienteNombre          string    `json:"cliente_nombre"`
	Secuencial             string    `json:"secuencial"`
	ClaveAcceso            string    `json:"clave_acceso"`
	Subtotal               float64   `json:"subtotal"`
	IVA                    float64   `json:"iva"`
	Total                  float64   `json:"total"`
	Estado                 string    `json:"estado"`
	ArchivoXML             string    `json:"archivo_xml"`
	ArchivoPDF             string    `json:"archivo_pdf"`
	FechaEmision           time.Time `json:"fecha_emision"`
	FechaAutorizacion      *time.Time `json:"fecha_autorizacion,omitempty"`
}
