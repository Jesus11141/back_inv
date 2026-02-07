package handlers

import (
	"database/sql"
	"electrodocs/internal/reportes/domain"
	"encoding/json"
	"net/http"
	"time"
)

type ReportesHandler struct {
	db *sql.DB
}

func NewReportesHandler(db *sql.DB) *ReportesHandler {
	return &ReportesHandler{db: db}
}

type ReporteFacturasResponse struct {
	Success bool               `json:"success"`
	Data    []domain.Factura   `json:"data"`
	Total   int                `json:"total"`
	Message string             `json:"message,omitempty"`
}

func (h *ReportesHandler) GetFacturasPorFecha(w http.ResponseWriter, r *http.Request) {
	fechaInicio := r.URL.Query().Get("fecha_inicio")
	fechaFin := r.URL.Query().Get("fecha_fin")

	if fechaInicio == "" || fechaFin == "" {
		http.Error(w, "fecha_inicio y fecha_fin son requeridos", http.StatusBadRequest)
		return
	}

	query := `
		SELECT id, company_id, cliente_identificacion, cliente_nombre, 
		       secuencial, COALESCE(clave_acceso, ''), subtotal, iva, total, 
		       estado, COALESCE(archivo_xml, ''), COALESCE(archivo_pdf, ''),
		       fecha_emision, fecha_autorizacion
		FROM facturas
		WHERE fecha_emision::date BETWEEN $1::date AND $2::date
		ORDER BY fecha_emision DESC
	`

	rows, err := h.db.Query(query, fechaInicio, fechaFin)
	if err != nil {
		http.Error(w, "Error consultando facturas: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	facturas := []domain.Factura{}
	for rows.Next() {
		var f domain.Factura
		var fechaAutorizacion sql.NullTime
		
		err := rows.Scan(
			&f.ID, &f.CompanyID, &f.ClienteIdentificacion, &f.ClienteNombre,
			&f.Secuencial, &f.ClaveAcceso, &f.Subtotal, &f.IVA, &f.Total,
			&f.Estado, &f.ArchivoXML, &f.ArchivoPDF,
			&f.FechaEmision, &fechaAutorizacion,
		)
		if err != nil {
			continue
		}
		
		if fechaAutorizacion.Valid {
			f.FechaAutorizacion = &fechaAutorizacion.Time
		}
		
		facturas = append(facturas, f)
	}

	response := ReporteFacturasResponse{
		Success: true,
		Data:    facturas,
		Total:   len(facturas),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *ReportesHandler) GetFacturaDetalle(w http.ResponseWriter, r *http.Request) {
	facturaID := r.URL.Query().Get("id")
	if facturaID == "" {
		http.Error(w, "id es requerido", http.StatusBadRequest)
		return
	}

	query := `
		SELECT id, company_id, cliente_identificacion, cliente_nombre, 
		       secuencial, COALESCE(clave_acceso, ''), subtotal, iva, total, 
		       estado, COALESCE(archivo_xml, ''), COALESCE(archivo_pdf, ''),
		       fecha_emision, fecha_autorizacion
		FROM facturas
		WHERE id = $1
	`

	var f domain.Factura
	var fechaAutorizacion sql.NullTime
	
	err := h.db.QueryRow(query, facturaID).Scan(
		&f.ID, &f.CompanyID, &f.ClienteIdentificacion, &f.ClienteNombre,
		&f.Secuencial, &f.ClaveAcceso, &f.Subtotal, &f.IVA, &f.Total,
		&f.Estado, &f.ArchivoXML, &f.ArchivoPDF,
		&f.FechaEmision, &fechaAutorizacion,
	)
	
	if err == sql.ErrNoRows {
		http.Error(w, "Factura no encontrada", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Error consultando factura: "+err.Error(), http.StatusInternalServerError)
		return
	}
	
	if fechaAutorizacion.Valid {
		f.FechaAutorizacion = &fechaAutorizacion.Time
	}

	response := map[string]interface{}{
		"success": true,
		"data":    f,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *ReportesHandler) GetResumenDiario(w http.ResponseWriter, r *http.Request) {
	fecha := r.URL.Query().Get("fecha")
	if fecha == "" {
		fecha = time.Now().Format("2006-01-02")
	}

	query := `
		SELECT 
			COUNT(*) as total_facturas,
			COALESCE(SUM(subtotal), 0) as total_subtotal,
			COALESCE(SUM(iva), 0) as total_iva,
			COALESCE(SUM(total), 0) as total_general,
			COUNT(CASE WHEN estado = 'autorizada' THEN 1 END) as autorizadas,
			COUNT(CASE WHEN estado = 'anulada' THEN 1 END) as anuladas
		FROM facturas
		WHERE fecha_emision::date = $1::date
	`

	var resumen struct {
		TotalFacturas  int     `json:"total_facturas"`
		TotalSubtotal  float64 `json:"total_subtotal"`
		TotalIVA       float64 `json:"total_iva"`
		TotalGeneral   float64 `json:"total_general"`
		Autorizadas    int     `json:"autorizadas"`
		Anuladas       int     `json:"anuladas"`
	}

	err := h.db.QueryRow(query, fecha).Scan(
		&resumen.TotalFacturas,
		&resumen.TotalSubtotal,
		&resumen.TotalIVA,
		&resumen.TotalGeneral,
		&resumen.Autorizadas,
		&resumen.Anuladas,
	)

	if err != nil {
		http.Error(w, "Error consultando resumen: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"data":    resumen,
		"fecha":   fecha,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
