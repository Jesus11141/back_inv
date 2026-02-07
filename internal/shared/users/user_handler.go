package users

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	db *sql.DB
}

func NewUserHandler(db *sql.DB) *UserHandler {
	return &UserHandler{db: db}
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	companyID := r.Context().Value("company_id").(string)

	query := `SELECT id, email, nombre, rol, active FROM users WHERE company_id = $1 ORDER BY nombre`
	rows, err := h.db.Query(query, companyID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var users []map[string]interface{}
	for rows.Next() {
		var id, email, nombre, rol string
		var active bool
		rows.Scan(&id, &email, &nombre, &rol, &active)
		users = append(users, map[string]interface{}{
			"id":     id,
			"email":  email,
			"nombre": nombre,
			"rol":    rol,
			"active": active,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    users,
	})
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	companyID := r.Context().Value("company_id").(string)

	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Nombre   string `json:"nombre"`
		Rol      string `json:"rol"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Error hashing password", http.StatusInternalServerError)
		return
	}

	query := `INSERT INTO users (company_id, email, password, nombre, rol) VALUES ($1, $2, $3, $4, $5)`
	_, err = h.db.Exec(query, companyID, req.Email, string(hashedPassword), req.Nombre, req.Rol)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Usuario creado",
	})
}
