package repository

import (
	"context"
	"database/sql"
)

// AuthRepository handles persistence for refresh tokens.
type AuthRepository interface {
	SaveRefreshToken(ctx context.Context, userID int64, token string) error
	FindRefreshToken(ctx context.Context, token string) (int64, error) // returns userID
	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteAllUserTokens(ctx context.Context, userID int64) error
}

type postgresAuthRepository struct {
	db *sql.DB
}

func NewPostgresAuthRepository(db *sql.DB) AuthRepository {
	return &postgresAuthRepository{db: db}
}

func (r *postgresAuthRepository) SaveRefreshToken(ctx context.Context, userID int64, token string) error {
	return nil // TODO: implement
}

func (r *postgresAuthRepository) FindRefreshToken(ctx context.Context, token string) (int64, error) {
	return 0, nil // TODO: implement
}

func (r *postgresAuthRepository) DeleteRefreshToken(ctx context.Context, token string) error {
	return nil // TODO: implement
}

func (r *postgresAuthRepository) DeleteAllUserTokens(ctx context.Context, userID int64) error {
	return nil // TODO: implement
}
