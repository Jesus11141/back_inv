package clientes

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

type ClientesHandler struct {
	db *sql.DB
}

func NewClientesHandler(db *sql.DB) *ClientesHandler {
	return &ClientesHandler{db: db}
}

type Cliente struct {
	ID             string `json:"id"`
	Identificacion string `json:"identificacion"`
	Nombre         string `json:"nombre"`
	Email          string `json:"email"`
	Telefono       string `json:"telefono"`
	Direccion      string `json:"direccion"`
	Tipo           string `json:"tipo"`
}

func (h *ClientesHandler) GetClientes(w http.ResponseWriter, r *http.Request) {
	identificacion := r.URL.Query().Get("identificacion")
	log.Printf("📥 GetClientes - identificacion: %s", identificacion)
	
	if identificacion != "" {
		h.getClienteByIdentificacion(w, r, identificacion)
		return
	}
	
	h.getAllClientes(w, r)
}

func (h *ClientesHandler) getClienteByIdentificacion(w http.ResponseWriter, r *http.Request, identificacion string) {
	log.Printf("🔍 Buscando cliente con identificacion: %s", identificacion)
	query := `SELECT id, identificacion, nombre, COALESCE(email, ''), COALESCE(telefono, ''), 
	          COALESCE(direccion, ''), COALESCE(tipo, '')
	          FROM clientes WHERE identificacion = $1`
	
	var cliente Cliente
	err := h.db.QueryRowContext(r.Context(), query, identificacion).Scan(
		&cliente.ID, &cliente.Identificacion, &cliente.Nombre, &cliente.Email,
		&cliente.Telefono, &cliente.Direccion, &cliente.Tipo,
	)
	
	if err == sql.ErrNoRows {
		log.Printf("❌ Cliente no encontrado: %s", identificacion)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"data":    nil,
		}); err != nil {
			log.Printf("Error encoding response: %v", err)
		}
		return
	}
	
	if err != nil {
		log.Printf("❌ Error buscando cliente: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	log.Printf("✅ Cliente encontrado: %s", cliente.Nombre)
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"_id":                cliente.ID,
			"identificacion":     cliente.Identificacion,
			"tipo_identificacion": cliente.Tipo,
			"nombres":            cliente.Nombre,
			"apellidos":          "",
			"email":              cliente.Email,
			"telefono":           cliente.Telefono,
			"direccion":          cliente.Direccion,
		},
	}); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

func (h *ClientesHandler) getAllClientes(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, identificacion, nombre, COALESCE(email, ''), COALESCE(telefono, ''), 
	          COALESCE(direccion, ''), COALESCE(tipo, '')
	          FROM clientes ORDER BY nombre LIMIT 100`
	
	rows, err := h.db.QueryContext(r.Context(), query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()
	
	clientes := []Cliente{}
	for rows.Next() {
		var c Cliente
		if err := rows.Scan(&c.ID, &c.Identificacion, &c.Nombre, &c.Email, &c.Telefono, &c.Direccion, &c.Tipo); err != nil {
			continue
		}
		clientes = append(clientes, c)
	}
	
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(clientes); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

func (h *ClientesHandler) CreateCliente(w http.ResponseWriter, r *http.Request) {
	log.Printf("📝 CreateCliente llamado")
	
	var requestData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		log.Printf("❌ Error decodificando JSON: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	log.Printf("📝 Request data: %+v", requestData)
	
	identificacion := getString(requestData, "identificacion")
	nombre := getString(requestData, "nombres")
	email := getString(requestData, "email")
	telefono := getString(requestData, "telefono")
	direccion := getString(requestData, "direccion")
	tipoIdent := getString(requestData, "tipo_identificacion")
	
	tipo := mapTipoIdentificacion(tipoIdent)
	
	log.Printf("📝 Creando cliente: %s - %s (tipo: %s)", nombre, identificacion, tipo)
	
	query := `INSERT INTO clientes (identificacion, nombre, email, telefono, direccion, tipo)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          ON CONFLICT (identificacion) DO UPDATE SET
	          nombre = EXCLUDED.nombre, email = EXCLUDED.email,
	          telefono = EXCLUDED.telefono, direccion = EXCLUDED.direccion
	          RETURNING id`
	
	var clienteID string
	err := h.db.QueryRowContext(r.Context(), query,
		identificacion, nombre, email, telefono, direccion, tipo,
	).Scan(&clienteID)
	
	if err != nil {
		log.Printf("❌ Error guardando cliente: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	log.Printf("✅ Cliente creado con ID: %s", clienteID)
	
	response := map[string]interface{}{
		"success": true,
		"data": map[string]string{
			"id":             clienteID,
			"identificacion": identificacion,
			"nombre":         nombre,
		},
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}

func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func mapTipoIdentificacion(tipo string) string {
	switch tipo {
	case "CI", "cedula":
		return "cedula"
	case "RUC", "ruc":
		return "ruc"
	case "PASAPORTE", "pasaporte":
		return "pasaporte"
	default:
		return "cedula"
	}
}
