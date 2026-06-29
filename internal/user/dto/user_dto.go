package dto

import (
	"time"

	"github.com/jayedbinnazir/user-management/internal/user/domain"
)

type CreateUserRequest struct {
	Name     string   `json:"name"     binding:"required,min=2,max=100"`
	Email    string   `json:"email"    binding:"required,email"`
	Password string   `json:"password" binding:"required,min=8"`
	Roles    []string `json:"roles"    binding:"required,min=1"`
}

type UpdateUserRequest struct {
	Name     *string `json:"name"      binding:"omitempty,min=2,max=100"`
	Email    *string `json:"email"     binding:"omitempty,email"`
	IsActive *bool   `json:"is_active"` // admin only
}

type ListUsersQuery struct {
	Limit  int    `form:"limit"  binding:"omitempty,min=1,max=100"`
	Offset int    `form:"offset" binding:"omitempty,min=0"`
	Search string `form:"search"`
}

type UserResponse struct {
	ID               int64    `json:"id"`
	Name             string   `json:"name"`
	Email            *string  `json:"email,omitempty"`
	CurrentAvatarURL *string  `json:"current_avatar_url,omitempty"`
	IsActive         bool     `json:"is_active"`
	Roles            []string `json:"roles"`
	CreatedAt        string   `json:"created_at"`
	UpdatedAt        string   `json:"updated_at"`
}

type ListUsersResponse struct {
	Data   []UserResponse `json:"data"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

type ProfilePictureResponse struct {
	ID         int64  `json:"id"`
	StorageKey string `json:"storage_key"`
	URL        string `json:"url"`
	IsCurrent  bool   `json:"is_current"`
	CreatedAt  string `json:"created_at"`
}

func ToUserResponse(u *domain.User) UserResponse {
	roles := u.Roles
	if roles == nil {
		roles = []string{}
	}
	return UserResponse{
		ID:               u.ID,
		Name:             u.Name,
		Email:            u.Email,
		CurrentAvatarURL: u.CurrentAvatarURL,
		IsActive:         u.IsActive,
		Roles:            roles,
		CreatedAt:        u.CreatedAt.Format(time.RFC3339),
		UpdatedAt:        u.UpdatedAt.Format(time.RFC3339),
	}
}

func ToProfilePictureResponse(p *domain.ProfilePicture) ProfilePictureResponse {
	return ProfilePictureResponse{
		ID:         p.ID,
		StorageKey: p.StorageKey,
		URL:        p.URL,
		IsCurrent:  p.IsCurrent,
		CreatedAt:  p.CreatedAt.Format(time.RFC3339),
	}
}
