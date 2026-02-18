package handlers

import (
	"encoding/json"
	"go-apirest-boilerplate/internal/db"
	"go-apirest-boilerplate/internal/services"
	"net/http"
)

type CreateUserRequest struct {
	Username string      `json:"username"`
	Password string      `json:"password"`
	Email    string      `json:"email"`
	Role     db.UserRole `json:"role"`
}

type UserHandler struct {
	UserService services.UserService
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	/*if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}
	*/
	var req CreateUserRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Erro ao decodificar JSON", http.StatusBadRequest)
		return
	}

	// Validação
	if req.Username == "" {
		http.Error(w, "O username não pode ser vazio", http.StatusBadRequest)
		return
	}
	if req.Password == "" {
		http.Error(w, "O password não pode ser vazio", http.StatusBadRequest)
		return
	}

	err = h.UserService.CreateUser(r.Context(), services.CreateUserDTO{
		Username: req.Username,
		Password: req.Password,
		Email:    req.Email,
		Role:     req.Role,
	})

	if err != nil {
		if err.Error() == "username já existe" {
			http.Error(w, "Username já existe", http.StatusConflict)
		} else {
			http.Error(w, "Erro ao criar usuário: "+err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Usuário criado com sucesso",
	})
}
