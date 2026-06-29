package service

import (
	"context"

	"github.com/jayedbinnazir/user-management/internal/role/domain"
	"github.com/jayedbinnazir/user-management/internal/role/dto"
	"github.com/jayedbinnazir/user-management/internal/role/repository"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
)

// systemRoles cannot be deleted or renamed — they are seeded at migration time.
var systemRoles = map[string]bool{
	"customer":    true,
	"seller":      true,
	"admin":       true,
	"super_admin": true,
}

type RoleService interface {
	GetByID(ctx context.Context, id int64) (*domain.Role, error)
	Create(ctx context.Context, req *dto.CreateRoleRequest) (*domain.Role, error)
	Update(ctx context.Context, id int64, req *dto.UpdateRoleRequest) (*domain.Role, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*domain.Role, int64, error)
}

type roleService struct {
	repo repository.RoleRepository
}

func NewRoleService(repo repository.RoleRepository) RoleService {
	return &roleService{repo: repo}
}

func (s *roleService) GetByID(ctx context.Context, id int64) (*domain.Role, error) {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, apperrors.NotFound("role")
	}
	return role, nil
}

func (s *roleService) Create(ctx context.Context, req *dto.CreateRoleRequest) (*domain.Role, error) {
	existing, err := s.repo.FindByName(ctx, req.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.Conflict("role name already exists")
	}
	return s.repo.Create(ctx, &domain.Role{
		Name:        req.Name,
		Description: req.Description,
	})
}

func (s *roleService) Update(ctx context.Context, id int64, req *dto.UpdateRoleRequest) (*domain.Role, error) {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role == nil {
		return nil, apperrors.NotFound("role")
	}

	if req.Name != "" && req.Name != role.Name {
		if systemRoles[role.Name] {
			return nil, apperrors.Forbidden("system roles cannot be renamed")
		}
		taken, err := s.repo.FindByName(ctx, req.Name)
		if err != nil {
			return nil, err
		}
		if taken != nil {
			return nil, apperrors.Conflict("role name already exists")
		}
		role.Name = req.Name
	}
	if req.Description != "" {
		role.Description = req.Description
	}

	return s.repo.Update(ctx, role)
}

func (s *roleService) Delete(ctx context.Context, id int64) error {
	role, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if role == nil {
		return apperrors.NotFound("role")
	}
	if systemRoles[role.Name] {
		return apperrors.Forbidden("system roles cannot be deleted")
	}
	return s.repo.Delete(ctx, id)
}

func (s *roleService) List(ctx context.Context, limit, offset int) ([]*domain.Role, int64, error) {
	roles, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}
