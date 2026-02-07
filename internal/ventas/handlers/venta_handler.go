package handlers

import (
	"encoding/json"
	"net/http"

	"electrodocs/internal/ventas/service"
)

type VentaHandler struct {
	ventaService *service.VentaService
}

func NewVentaHandler(ventaService *service.VentaService) *VentaHandler {
	return &VentaHandler{ventaService: ventaService}
}

func (h *VentaHandler) RealizarVenta(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req service.RealizarVentaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido: "+err.Error(), http.StatusBadRequest)
		return
	}

	venta, err := h.ventaService.RealizarVenta(r.Context(), &req)
	if err != nil {
		http.Error(w, "Error realizando venta: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"venta":   venta,
	})
}
