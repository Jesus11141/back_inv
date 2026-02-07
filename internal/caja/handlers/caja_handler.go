package handlers

import (
	"encoding/json"
	"net/http"

	"electrodocs/internal/caja/service"
)

type CajaHandler struct {
	cajaService *service.CajaService
}

func NewCajaHandler(cajaService *service.CajaService) *CajaHandler {
	return &CajaHandler{cajaService: cajaService}
}

type AbrirCajaRequest struct {
	SucursalID   string  `json:"sucursal_id"`
	CajeroID     string  `json:"cajero_id"`
	MontoInicial float64 `json:"monto_inicial"`
}

func (h *CajaHandler) AbrirCaja(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req AbrirCajaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}

	apertura, err := h.cajaService.AbrirCaja(r.Context(), req.SucursalID, req.CajeroID, req.MontoInicial)
	if err != nil {
		http.Error(w, "Error abriendo caja: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"apertura": apertura,
		"message":  "Caja abierta exitosamente",
	})
}

func (h *CajaHandler) GetCajaActiva(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	cajeroID := r.URL.Query().Get("cajero_id")
	if cajeroID == "" {
		http.Error(w, "cajero_id es requerido", http.StatusBadRequest)
		return
	}

	apertura, err := h.cajaService.GetAperturaActiva(r.Context(), cajeroID)
	if err != nil {
		http.Error(w, "Error obteniendo caja: "+err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"apertura": apertura,
	})
}
