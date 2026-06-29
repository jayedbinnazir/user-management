package repository

import (
	"context"
	"database/sql"

	"github.com/jayedbinnazir/user-management/internal/user/domain"
)

type UserRepository interface {
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) (*domain.User, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)
}

type postgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	return nil, nil // TODO: implement
}

func (r *postgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, nil // TODO: implement
}

func (r *postgresUserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	return nil, nil // TODO: implement
}

func (r *postgresUserRepository) Update(ctx context.Context, user *domain.User) (*domain.User, error) {
	return nil, nil // TODO: implement
}

func (r *postgresUserRepository) Delete(ctx context.Context, id int64) error {
	return nil // TODO: implement
}

func (r *postgresUserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	return nil, nil // TODO: implement
}
