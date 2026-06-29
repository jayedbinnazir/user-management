package service

import (
	"context"

	"github.com/jayedbinnazir/user-management/internal/auth/domain"
	"github.com/jayedbinnazir/user-management/internal/auth/dto"
	"github.com/jayedbinnazir/user-management/internal/auth/repository"
)

type AuthService interface {
	Login(ctx context.Context, req *dto.LoginRequest) (*domain.Token, error)
	Refresh(ctx context.Context, req *dto.RefreshRequest) (*domain.Token, error)
	Logout(ctx context.Context, refreshToken string) error
}

type authService struct {
	repo      repository.AuthRepository
	jwtSecret string
	jwtExpiry string
}

func NewAuthService(repo repository.AuthRepository, jwtSecret, jwtExpiry string) AuthService {
	return &authService{
		repo:      repo,
		jwtSecret: jwtSecret,
		jwtExpiry: jwtExpiry,
	}
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest) (*domain.Token, error) {
	return nil, nil // TODO: verify credentials, issue JWT + refresh token
}

func (s *authService) Refresh(ctx context.Context, req *dto.RefreshRequest) (*domain.Token, error) {
	return nil, nil // TODO: validate refresh token, issue new JWT
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	return s.repo.DeleteRefreshToken(ctx, refreshToken)
}
