package service

import (
	"context"
	"fmt"

	userdomain "github.com/jayedbinnazir/user-management/internal/user/domain"
	"github.com/jayedbinnazir/user-management/internal/auth/dto"
	"github.com/jayedbinnazir/user-management/internal/auth/repository"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/session"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, req *dto.RegisterRequest) (*userdomain.User, *session.Session, error)
	Login(ctx context.Context, req *dto.LoginRequest, guestSessionID string) (*userdomain.User, *session.Session, error)
	Logout(ctx context.Context, sessionID string) error
	CreateGuestSession(ctx context.Context) (*session.Session, error)
}

type authService struct {
	repo         repository.AuthRepository
	sessionStore *session.Store
}

func NewAuthService(repo repository.AuthRepository, sessionStore *session.Store) AuthService {
	return &authService{repo: repo, sessionStore: sessionStore}
}

func (s *authService) Register(ctx context.Context, req *dto.RegisterRequest) (*userdomain.User, *session.Session, error) {
	existing, err := s.repo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, err
	}
	if existing != nil {
		return nil, nil, apperrors.Conflict("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}
	hashStr := string(hash)

	user := &userdomain.User{
		Name:         req.Name,
		Email:        &req.Email,
		PasswordHash: &hashStr,
		IsActive:     true,
		IsGuest:      false,
	}

	user, err = s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, nil, err
	}

	if err := s.repo.AssignRole(ctx, user.ID, "customer"); err != nil {
		return nil, nil, fmt.Errorf("assign role: %w", err)
	}
	user.Roles = []string{"customer"}

	sess := &session.Session{
		UserID:  &user.ID,
		Email:   req.Email,
		Roles:   user.Roles,
		IsGuest: false,
	}
	if err := s.sessionStore.Create(ctx, sess); err != nil {
		return nil, nil, fmt.Errorf("create session: %w", err)
	}

	return user, sess, nil
}

func (s *authService) Login(ctx context.Context, req *dto.LoginRequest, guestSessionID string) (*userdomain.User, *session.Session, error) {
	user, err := s.repo.FindUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, err
	}
	if user == nil || user.PasswordHash == nil {
		return nil, nil, apperrors.Unauthorized("invalid credentials")
	}
	if !user.IsActive {
		return nil, nil, apperrors.Forbidden("account is deactivated")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, nil, apperrors.Unauthorized("invalid credentials")
	}

	roles, err := s.repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	user.Roles = roles

	// Clean up guest session after successful login
	if guestSessionID != "" {
		_ = s.sessionStore.Delete(ctx, guestSessionID)
	}

	email := ""
	if user.Email != nil {
		email = *user.Email
	}

	sess := &session.Session{
		UserID:  &user.ID,
		Email:   email,
		Roles:   roles,
		IsGuest: false,
	}
	if err := s.sessionStore.Create(ctx, sess); err != nil {
		return nil, nil, fmt.Errorf("create session: %w", err)
	}

	return user, sess, nil
}

func (s *authService) Logout(ctx context.Context, sessionID string) error {
	return s.sessionStore.Delete(ctx, sessionID)
}

func (s *authService) CreateGuestSession(ctx context.Context) (*session.Session, error) {
	sess := &session.Session{IsGuest: true}
	if err := s.sessionStore.Create(ctx, sess); err != nil {
		return nil, fmt.Errorf("create guest session: %w", err)
	}
	return sess, nil
}
