package service

import (
	"context"

	"github.com/jayedbinnazir/user-management/internal/role/domain"
	"github.com/jayedbinnazir/user-management/internal/role/dto"
	"github.com/jayedbinnazir/user-management/internal/role/repository"
)

type RoleService interface {
	GetByID(ctx context.Context, id int64) (*domain.Role, error)
	Create(ctx context.Context, req *dto.CreateRoleRequest) (*domain.Role, error)
	Update(ctx context.Context, id int64, req *dto.UpdateRoleRequest) (*domain.Role, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*domain.Role, error)
}

type roleService struct {
	repo repository.RoleRepository
}

func NewRoleService(repo repository.RoleRepository) RoleService {
	return &roleService{repo: repo}
}

func (s *roleService) GetByID(ctx context.Context, id int64) (*domain.Role, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *roleService) Create(ctx context.Context, req *dto.CreateRoleRequest) (*domain.Role, error) {
	return nil, nil // TODO: implement
}

func (s *roleService) Update(ctx context.Context, id int64, req *dto.UpdateRoleRequest) (*domain.Role, error) {
	return nil, nil // TODO: implement
}

func (s *roleService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *roleService) List(ctx context.Context, limit, offset int) ([]*domain.Role, error) {
	return s.repo.List(ctx, limit, offset)
}
