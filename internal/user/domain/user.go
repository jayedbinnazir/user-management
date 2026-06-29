package domain

import "time"

type User struct {
	ID               int64     `json:"id"`
	Name             string    `json:"name"`
	Email            *string   `json:"email,omitempty"` // nullable: OAuth-only users may have no email
	PasswordHash     *string   `json:"-"`
	CurrentAvatarURL *string   `json:"current_avatar_url,omitempty"`
	IsActive         bool      `json:"is_active"`
	IsGuest          bool      `json:"is_guest"`
	Roles            []string  `json:"roles,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
