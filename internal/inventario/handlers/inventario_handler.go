package handlers

import (
	"electrodocs/internal/inventario/domain"
	"electrodocs/internal/inventario/service"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type InventarioHandler struct {
	service *service.InventarioService
}

func NewInventarioHandler(svc *service.InventarioService) *InventarioHandler {
	return &InventarioHandler{service: svc}
}

func (h *InventarioHandler) CreateProducto(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Codigo              string  `json:"codigo"`
		Nombre              string  `json:"nombre"`
		Precio              float64 `json:"precio"`
		PrecioPVP           float64 `json:"precio_pvp"`
		PrecioIntermedio    float64 `json:"precio_intermedio"`
		PrecioDistribuidor  float64 `json:"precio_distribuidor"`
		Stock               int     `json:"stock"`
		SucursalID          string  `json:"sucursal_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	companyID, ok := r.Context().Value("company_id").(string)
	if !ok || companyID == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	producto := &domain.Producto{
		ID:                  uuid.New().String(),
		CompanyID:           companyID,
		Codigo:              req.Codigo,
		Nombre:              req.Nombre,
		Precio:              req.Precio,
		PrecioPVP:           req.PrecioPVP,
		PrecioIntermedio:    req.PrecioIntermedio,
		PrecioDistribuidor:  req.PrecioDistribuidor,
		IVA:                 true,
		Activo:              true,
	}

	if err := h.service.CreateProducto(r.Context(), producto, req.SucursalID, req.Stock); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto creado",
		"data":    map[string]string{"id": producto.ID},
	})
}

func (h *InventarioHandler) GetProductos(w http.ResponseWriter, r *http.Request) {
	productos, err := h.service.GetProductosConInventario(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    productos,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (h *InventarioHandler) UpdateProducto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	productoID := path[len("/api/inventario/productos/"):]
	if productoID == "" {
		http.Error(w, "Product ID is required", http.StatusBadRequest)
		return
	}

	var req struct {
		Codigo             string  `json:"codigo"`
		Nombre             string  `json:"nombre"`
		Precio             float64 `json:"precio"`
		PrecioPVP          float64 `json:"precio_pvp"`
		PrecioIntermedio   float64 `json:"precio_intermedio"`
		PrecioDistribuidor float64 `json:"precio_distribuidor"`
		Stock              int     `json:"stock"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Validar código duplicado
	if err := h.service.ValidateCodigoUpdate(r.Context(), productoID, req.Codigo); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	producto := &domain.Producto{
		ID:                 productoID,
		Codigo:             req.Codigo,
		Nombre:             req.Nombre,
		Precio:             req.Precio,
		PrecioPVP:          req.PrecioPVP,
		PrecioIntermedio:   req.PrecioIntermedio,
		PrecioDistribuidor: req.PrecioDistribuidor,
		IVA:                true,
		Activo:             true,
	}

	if err := h.service.UpdateProducto(r.Context(), producto, req.Stock); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto actualizado",
	})
}

func (h *InventarioHandler) MoverProducto(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProductID    string `json:"product_id"`
		FromSucursal string `json:"from_sucursal"`
		ToSucursal   string `json:"to_sucursal"`
		Quantity     int    `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.service.MoverProductoEntreSucursales(r.Context(), req.ProductID, req.FromSucursal, req.ToSucursal, req.Quantity); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto movido exitosamente",
	})
}

func (h *InventarioHandler) DeleteProducto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	path := r.URL.Path
	productoID := path[len("/api/inventario/productos/"):]
	if productoID == "" {
		http.Error(w, "Product ID is required", http.StatusBadRequest)
		return
	}

	if err := h.service.DeleteProducto(r.Context(), productoID); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Producto eliminado",
	})
}
