package handlers

import (
	"cloudagenda-go-backend/internal/config"
	"cloudagenda-go-backend/internal/db"
	"context"
	"crypto/sha1"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/pbkdf2"
)

type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Message string `json:"message"`
	Token   string `json:"token,omitempty"`
}

type AuthHandler struct {
	Queries *db.Queries
	DB      *sql.DB
}

func (h *AuthHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req AuthRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Erro ao decodificar JSON", http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" {
		http.Error(w, "Username e password são obrigatórios", http.StatusBadRequest)
		return
	}

	if h.DB == nil {
		http.Error(w, "Erro de conexão com o banco de dados", http.StatusInternalServerError)
		return
	}

	user, err := h.Queries.GetUserByUsername(context.Background(), sql.NullString{String: req.Username, Valid: true})
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Usuário ou senha inválidos", http.StatusUnauthorized)
		} else {
			http.Error(w, "Erro ao buscar usuário", http.StatusInternalServerError)
		}
		return
	}

	// Verificação da senha com PBKDF2 (SHA1, 10000 iterações, 64 bytes)
	// Equivalente ao código JS:
	// const salt2 = Buffer.from(user.salt, 'base64');
	// const hashedPassword = crypto.pbkdf2Sync(bodyPassword, salt2, 10000, 64, 'sha1').toString('base64');

	salt, err := base64.StdEncoding.DecodeString(user.Salt.String)
	if err != nil {
		http.Error(w, "Erro ao processar salt do usuário", http.StatusInternalServerError)
		return
	}

	dk := pbkdf2.Key([]byte(req.Password), salt, 10000, 64, sha1.New)
	hashedPassword := base64.StdEncoding.EncodeToString(dk)

	if hashedPassword != user.HashedPassword.String {
		http.Error(w, "Usuário ou senha inválidos", http.StatusUnauthorized)
		return
	}

	if !user.Enable.Bool {
		http.Error(w, "Usuário inativo", http.StatusUnauthorized)
		return
	}

	// Criar o token JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":        user.ID,
		"username":  user.Username.String,
		"role":      user.Role.UserRole,
		"createdAt": time.Now().Format("2006-01-02 15:04"),
		//"exp":       time.Now().Add(time.Hour * 24).Unix(), // Expira em 24 horas
	})

	tokenString, err := token.SignedString([]byte(config.GetJWTSecret()))
	if err != nil {
		http.Error(w, "Erro ao gerar token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(AuthResponse{
		Message: "Autenticação bem-sucedida!",
		Token:   tokenString,
	})
}
