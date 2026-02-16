package middleware

import (
	"cloudagenda-go-backend/internal/config"
	"cloudagenda-go-backend/internal/db"
	"context"
	"net/http"
	"strings"

	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserClaimsKey contextKey = "userClaims"

type cacheItem struct {
	Enable    bool
	ExpiresAt time.Time
}

var (
	userCache = make(map[int32]*cacheItem)
	cacheMu   sync.RWMutex
)

const cacheTTL = 5 * time.Minute

func AuthMiddleware(queries *db.Queries) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Token de autorização não fornecido", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Formato de token inválido", http.StatusUnauthorized)
				return
			}

			tokenString := parts[1]
			claims := jwt.MapClaims{}

			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
				return []byte(config.GetJWTSecret()), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Token inválido ou expirado", http.StatusUnauthorized)
				return
			}

			// Validar se o usuário está ativo no banco de dados
			userIDFloat, ok := claims["id"].(float64)
			if !ok {
				http.Error(w, "Token inválido: ID do usuário não encontrado", http.StatusUnauthorized)
				return
			}
			userID := int32(userIDFloat)
			var isEnable bool

			// Verificar cache
			cacheMu.Lock()
			if item, ok := userCache[userID]; ok && time.Now().Before(item.ExpiresAt) {
				// Cache hit e válido: renova por mais 5 minutos
				item.ExpiresAt = time.Now().Add(cacheTTL)
				isEnable = item.Enable
				cacheMu.Unlock()
			} else {
				// Cache miss ou expirado: consulta banco
				cacheMu.Unlock() // Destrava para não bloquear o banco
				user, err := queries.GetUser(r.Context(), userID)
				if err != nil {
					http.Error(w, "Usuário não encontrado ou erro no banco", http.StatusUnauthorized)
					return
				}
				isEnable = user.Enable.Bool

				// Atualiza/Cria no cache
				cacheMu.Lock()
				userCache[userID] = &cacheItem{
					Enable:    isEnable,
					ExpiresAt: time.Now().Add(cacheTTL),
				}
				cacheMu.Unlock()
			}

			if !isEnable {
				http.Error(w, "Usuário inativo", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	}
}

func AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, ok := r.Context().Value(UserClaimsKey).(jwt.MapClaims)
		if !ok {
			http.Error(w, "Erro ao obter informações do usuário", http.StatusInternalServerError)
			return
		}

		role, ok := claims["role"].(string)
		if !ok || role != "ADMIN" {
			http.Error(w, "Acesso negado: Somente administradores podem realizar esta ação", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	}
}
