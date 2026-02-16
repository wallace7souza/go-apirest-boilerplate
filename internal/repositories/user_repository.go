package repositories

import (
	db2 "cloudagenda-go-backend/internal/db"
	"context"
	"database/sql"
)

type UserRepository interface {
	GetUserByUsername(ctx context.Context, username string) (db2.User, error)
	CreateUser(ctx context.Context, params db2.CreateUserParams) (sql.Result, error)
}

type userRepository struct {
	queries *db2.Queries
	db      *sql.DB
}

func NewUserRepository(queries *db2.Queries, db *sql.DB) UserRepository {
	return &userRepository{
		queries: queries,
		db:      db,
	}
}

func (r *userRepository) GetUserByUsername(ctx context.Context, username string) (db2.User, error) {
	return r.queries.GetUserByUsername(ctx, sql.NullString{String: username, Valid: true})
}

func (r *userRepository) CreateUser(ctx context.Context, params db2.CreateUserParams) (sql.Result, error) {
	return r.queries.CreateUser(ctx, params)
}
