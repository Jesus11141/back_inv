package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
)

type SucursalesHandler struct {
	db *sql.DB
}

func NewSucursalesHandler(db *sql.DB) *SucursalesHandler {
	return &SucursalesHandler{db: db}
}

func (h *SucursalesHandler) GetSucursales(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, nombre, codigo, direccion FROM branch_offices WHERE activo = true ORDER BY nombre`
	
	rows, err := h.db.Query(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var sucursales []map[string]interface{}
	for rows.Next() {
		var id, nombre, codigo, direccion string
		if err := rows.Scan(&id, &nombre, &codigo, &direccion); err != nil {
			continue
		}
		sucursales = append(sucursales, map[string]interface{}{
			"id":        id,
			"nombre":    nombre,
			"codigo":    codigo,
			"direccion": direccion,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    sucursales,
	})
}

func (h *SucursalesHandler) CreateSucursal(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CompanyID string `json:"company_id"`
		Nombre    string `json:"nombre"`
		Codigo    string `json:"codigo"`
		Direccion string `json:"direccion"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.CompanyID == "" {
		req.CompanyID = "550e8400-e29b-41d4-a716-446655440000" // Default para pruebas
	}

	query := `INSERT INTO branch_offices (company_id, nombre, codigo, direccion) 
	          VALUES ($1, $2, $3, $4) RETURNING id`
	
	var id string
	err := h.db.QueryRow(query, req.CompanyID, req.Nombre, req.Codigo, req.Direccion).Scan(&id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    map[string]string{"id": id},
	})
}

func (h *SucursalesHandler) UpdateSucursal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	sucursalID := path[len("/api/sucursales/"):]
	if sucursalID == "" {
		http.Error(w, "Sucursal ID is required", http.StatusBadRequest)
		return
	}

	var req struct {
		Nombre    string `json:"nombre"`
		Codigo    string `json:"codigo"`
		Direccion string `json:"direccion"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	query := `UPDATE branch_offices SET nombre = $1, codigo = $2, direccion = $3 WHERE id = $4`
	_, err := h.db.Exec(query, req.Nombre, req.Codigo, req.Direccion, sucursalID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Sucursal actualizada",
	})
}

func (h *SucursalesHandler) DeleteSucursal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	sucursalID := path[len("/api/sucursales/"):]
	if sucursalID == "" {
		http.Error(w, "Sucursal ID is required", http.StatusBadRequest)
		return
	}

	query := `UPDATE branch_offices SET activo = false WHERE id = $1`
	_, err := h.db.Exec(query, sucursalID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Sucursal eliminada",
	})
}
