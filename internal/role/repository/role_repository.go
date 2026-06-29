package repository

import (
	"context"
	"database/sql"

	"github.com/jayedbinnazir/user-management/internal/role/domain"
)

type RoleRepository interface {
	FindByID(ctx context.Context, id int64) (*domain.Role, error)
	FindByName(ctx context.Context, name string) (*domain.Role, error)
	Create(ctx context.Context, role *domain.Role) (*domain.Role, error)
	Update(ctx context.Context, role *domain.Role) (*domain.Role, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*domain.Role, error)
}

type postgresRoleRepository struct {
	db *sql.DB
}

func NewPostgresRoleRepository(db *sql.DB) RoleRepository {
	return &postgresRoleRepository{db: db}
}

func (r *postgresRoleRepository) FindByID(ctx context.Context, id int64) (*domain.Role, error) {
	return nil, nil // TODO: implement
}

func (r *postgresRoleRepository) FindByName(ctx context.Context, name string) (*domain.Role, error) {
	return nil, nil // TODO: implement
}

func (r *postgresRoleRepository) Create(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	return nil, nil // TODO: implement
}

func (r *postgresRoleRepository) Update(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	return nil, nil // TODO: implement
}

func (r *postgresRoleRepository) Delete(ctx context.Context, id int64) error {
	return nil // TODO: implement
}

func (r *postgresRoleRepository) List(ctx context.Context, limit, offset int) ([]*domain.Role, error) {
	return nil, nil // TODO: implement
}
