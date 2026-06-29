package domain

import "time"

type OAuthProvider string

const (
	ProviderGoogle    OAuthProvider = "google"
	ProviderFacebook  OAuthProvider = "facebook"
	ProviderInstagram OAuthProvider = "instagram"
)

type OAuthAccount struct {
	ID             int64         `json:"id"`
	UserID         int64         `json:"user_id"`
	Provider       OAuthProvider `json:"provider"`
	ProviderUserID string        `json:"provider_user_id"`
	AccessToken    string        `json:"-"`
	RefreshToken   string        `json:"-"`
	ExpiresAt      *time.Time    `json:"expires_at,omitempty"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// OAuthUserInfo is the normalized profile returned by any OAuth provider.
type OAuthUserInfo struct {
	Provider       OAuthProvider
	ProviderUserID string
	Name           string
	Email          *string // Instagram may not provide email
	AvatarURL      *string
}
