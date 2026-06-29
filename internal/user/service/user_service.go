package service

import (
	"context"
	"io"

	"github.com/jayedbinnazir/user-management/internal/user/domain"
	"github.com/jayedbinnazir/user-management/internal/user/dto"
	"github.com/jayedbinnazir/user-management/internal/user/repository"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/storage"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	Create(ctx context.Context, req *dto.CreateUserRequest) (*domain.User, error)
	Update(ctx context.Context, id int64, req *dto.UpdateUserRequest) (*domain.User, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, q *dto.ListUsersQuery) ([]*domain.User, int64, error)
	UpdateAvatar(ctx context.Context, userID int64, storageKey string, reader io.Reader, size int64, contentType string) (*domain.User, error)
	GetAvatarHistory(ctx context.Context, userID int64) ([]*domain.ProfilePicture, error)
}

type userService struct {
	repo    repository.UserRepository
	storage storage.Storage
}

func NewUserService(repo repository.UserRepository, store storage.Storage) UserService {
	return &userService{repo: repo, storage: store}
}

func (s *userService) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, apperrors.NotFound("user")
	}
	return u, nil
}

func (s *userService) Create(ctx context.Context, req *dto.CreateUserRequest) (*domain.User, error) {
	existing, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.Conflict("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperrors.Internal()
	}
	hashStr := string(hash)
	email := req.Email

	u := &domain.User{
		Name:         req.Name,
		Email:        &email,
		PasswordHash: &hashStr,
		IsActive:     true,
		IsGuest:      false,
	}

	created, err := s.repo.Create(ctx, u)
	if err != nil {
		return nil, err
	}

	if err := s.repo.AssignRoles(ctx, created.ID, req.Roles); err != nil {
		return nil, err
	}

	created.Roles = req.Roles
	return created, nil
}

func (s *userService) Update(ctx context.Context, id int64, req *dto.UpdateUserRequest) (*domain.User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, apperrors.NotFound("user")
	}

	if req.Name != nil {
		u.Name = *req.Name
	}
	if req.Email != nil {
		if u.Email == nil || *req.Email != *u.Email {
			taken, err := s.repo.FindByEmail(ctx, *req.Email)
			if err != nil {
				return nil, err
			}
			if taken != nil && taken.ID != id {
				return nil, apperrors.Conflict("email already in use")
			}
		}
		u.Email = req.Email
	}
	if req.IsActive != nil {
		u.IsActive = *req.IsActive
	}

	return s.repo.Update(ctx, u)
}

func (s *userService) Delete(ctx context.Context, id int64) error {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if u == nil {
		return apperrors.NotFound("user")
	}
	return s.repo.Delete(ctx, id)
}

func (s *userService) List(ctx context.Context, q *dto.ListUsersQuery) ([]*domain.User, int64, error) {
	limit := q.Limit
	if limit == 0 {
		limit = 20
	}
	users, err := s.repo.List(ctx, limit, q.Offset, q.Search)
	if err != nil {
		return nil, 0, err
	}
	total, err := s.repo.Count(ctx, q.Search)
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (s *userService) UpdateAvatar(ctx context.Context, userID int64, storageKey string, reader io.Reader, size int64, contentType string) (*domain.User, error) {
	url, err := s.storage.Upload(ctx, storageKey, reader, size, contentType)
	if err != nil {
		return nil, apperrors.Internal()
	}

	if err := s.repo.UpdateAvatar(ctx, userID, storageKey, url); err != nil {
		return nil, err
	}

	return s.repo.FindByID(ctx, userID)
}

func (s *userService) GetAvatarHistory(ctx context.Context, userID int64) ([]*domain.ProfilePicture, error) {
	if _, err := s.GetByID(ctx, userID); err != nil {
		return nil, err
	}
	return s.repo.GetAvatarHistory(ctx, userID)
}
