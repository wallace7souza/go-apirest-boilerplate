package services

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"database/sql"
	"encoding/base64"
	"errors"
	db2 "go-apirest-boilerplate/internal/db"
	"go-apirest-boilerplate/internal/repositories"
	"time"

	"golang.org/x/crypto/pbkdf2"
)

type CreateUserDTO struct {
	Username string
	Password string
	Email    string
	Role     db2.UserRole
}

type UserService interface {
	CreateUser(ctx context.Context, dto CreateUserDTO) error
}

type userService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{
		repo: repo,
	}
}

func (s *userService) CreateUser(ctx context.Context, dto CreateUserDTO) error {
	// Verificar se o username já existe
	_, err := s.repo.GetUserByUsername(ctx, dto.Username)
	if err == nil {
		return errors.New("username já existe")
	} else if err != sql.ErrNoRows {
		return err
	}

	// Gerar salt
	saltBytes := make([]byte, 16)
	if _, err := rand.Read(saltBytes); err != nil {
		return err
	}
	salt := base64.StdEncoding.EncodeToString(saltBytes)

	// Hash password
	dk := pbkdf2.Key([]byte(dto.Password), saltBytes, 10000, 64, sha1.New)
	hashedPassword := base64.StdEncoding.EncodeToString(dk)

	// Papel padrão se não fornecido
	role := dto.Role
	if role == "" {
		role = db2.UserRoleUSER
	}

	// Criar usuário
	now := time.Now()
	_, err = s.repo.CreateUser(ctx, db2.CreateUserParams{
		Username:       sql.NullString{String: dto.Username, Valid: true},
		Email:          sql.NullString{String: dto.Email, Valid: dto.Email != ""},
		Salt:           sql.NullString{String: salt, Valid: true},
		HashedPassword: sql.NullString{String: hashedPassword, Valid: true},
		Role:           db2.NullUserRole{UserRole: role, Valid: true},
		Enable:         sql.NullBool{Bool: true, Valid: true},
		CreatedAt:      now,
		UpdatedAt:      now,
	})

	return err
}
