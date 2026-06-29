package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	authdomain "github.com/jayedbinnazir/user-management/internal/auth/domain"
	"github.com/jayedbinnazir/user-management/internal/auth/repository"
	userdomain "github.com/jayedbinnazir/user-management/internal/user/domain"
	"github.com/jayedbinnazir/user-management/internal/config"
	apperrors "github.com/jayedbinnazir/user-management/pkg/errors"
	"github.com/jayedbinnazir/user-management/pkg/session"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/facebook"
	"golang.org/x/oauth2/google"
)

type OAuthService interface {
	GetAuthURL(ctx context.Context, provider authdomain.OAuthProvider) (authURL, state string, err error)
	HandleCallback(ctx context.Context, provider authdomain.OAuthProvider, code, state, guestSessionID string) (*userdomain.User, *session.Session, error)
}

type oauthService struct {
	repo         repository.AuthRepository
	sessionStore *session.Store
	configs      map[authdomain.OAuthProvider]*oauth2.Config
}

func NewOAuthService(repo repository.AuthRepository, sessionStore *session.Store, cfg *config.OAuthConfig) OAuthService {
	instagramEndpoint := oauth2.Endpoint{
		AuthURL:  "https://api.instagram.com/oauth/authorize",
		TokenURL: "https://api.instagram.com/oauth/access_token",
	}

	configs := map[authdomain.OAuthProvider]*oauth2.Config{
		authdomain.ProviderGoogle: {
			ClientID:     cfg.Google.ClientID,
			ClientSecret: cfg.Google.ClientSecret,
			RedirectURL:  cfg.Google.RedirectURL,
			Scopes:       []string{"openid", "profile", "email"},
			Endpoint:     google.Endpoint,
		},
		authdomain.ProviderFacebook: {
			ClientID:     cfg.Facebook.ClientID,
			ClientSecret: cfg.Facebook.ClientSecret,
			RedirectURL:  cfg.Facebook.RedirectURL,
			Scopes:       []string{"public_profile", "email"},
			Endpoint:     facebook.Endpoint,
		},
		authdomain.ProviderInstagram: {
			ClientID:     cfg.Instagram.ClientID,
			ClientSecret: cfg.Instagram.ClientSecret,
			RedirectURL:  cfg.Instagram.RedirectURL,
			Scopes:       []string{"user_profile", "user_media"},
			Endpoint:     instagramEndpoint,
		},
	}

	return &oauthService{repo: repo, sessionStore: sessionStore, configs: configs}
}

func (s *oauthService) GetAuthURL(ctx context.Context, provider authdomain.OAuthProvider) (string, string, error) {
	cfg, ok := s.configs[provider]
	if !ok {
		return "", "", apperrors.BadRequest("unsupported oauth provider")
	}

	state := fmt.Sprintf("%d", time.Now().UnixNano())
	if err := s.sessionStore.SaveOAuthState(ctx, state, string(provider)); err != nil {
		return "", "", fmt.Errorf("save oauth state: %w", err)
	}

	return cfg.AuthCodeURL(state, oauth2.AccessTypeOffline), state, nil
}

func (s *oauthService) HandleCallback(ctx context.Context, provider authdomain.OAuthProvider, code, state, guestSessionID string) (*userdomain.User, *session.Session, error) {
	storedProvider, err := s.sessionStore.ConsumeOAuthState(ctx, state)
	if err != nil || storedProvider != string(provider) {
		return nil, nil, apperrors.BadRequest("invalid or expired oauth state")
	}

	cfg := s.configs[provider]
	token, err := cfg.Exchange(ctx, code)
	if err != nil {
		return nil, nil, fmt.Errorf("oauth token exchange: %w", err)
	}

	info, err := s.fetchUserInfo(ctx, provider, token)
	if err != nil {
		return nil, nil, err
	}

	user, err := s.findOrCreateUser(ctx, info, token)
	if err != nil {
		return nil, nil, err
	}

	roles, err := s.repo.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	user.Roles = roles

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

func (s *oauthService) fetchUserInfo(ctx context.Context, provider authdomain.OAuthProvider, token *oauth2.Token) (*authdomain.OAuthUserInfo, error) {
	client := s.configs[provider].Client(ctx, token)

	switch provider {
	case authdomain.ProviderGoogle:
		return fetchJSON[googleUserInfo](client, "https://www.googleapis.com/oauth2/v2/userinfo", func(g googleUserInfo) *authdomain.OAuthUserInfo {
			info := &authdomain.OAuthUserInfo{
				Provider:       authdomain.ProviderGoogle,
				ProviderUserID: g.ID,
				Name:           g.Name,
			}
			if g.Email != "" {
				info.Email = &g.Email
			}
			if g.Picture != "" {
				info.AvatarURL = &g.Picture
			}
			return info
		})

	case authdomain.ProviderFacebook:
		return fetchJSON[facebookUserInfo](client, "https://graph.facebook.com/me?fields=id,name,email,picture", func(f facebookUserInfo) *authdomain.OAuthUserInfo {
			info := &authdomain.OAuthUserInfo{
				Provider:       authdomain.ProviderFacebook,
				ProviderUserID: f.ID,
				Name:           f.Name,
			}
			if f.Email != "" {
				info.Email = &f.Email
			}
			return info
		})

	case authdomain.ProviderInstagram:
		return fetchJSON[instagramUserInfo](client, "https://graph.instagram.com/me?fields=id,username,name", func(i instagramUserInfo) *authdomain.OAuthUserInfo {
			name := i.Name
			if name == "" {
				name = i.Username
			}
			return &authdomain.OAuthUserInfo{
				Provider:       authdomain.ProviderInstagram,
				ProviderUserID: i.ID,
				Name:           name,
				// Instagram Basic Display API does not provide email
			}
		})
	}

	return nil, apperrors.BadRequest("unsupported provider")
}

func (s *oauthService) findOrCreateUser(ctx context.Context, info *authdomain.OAuthUserInfo, token *oauth2.Token) (*userdomain.User, error) {
	// 1. Check existing OAuth link
	user, err := s.repo.FindUserByOAuth(ctx, info.Provider, info.ProviderUserID)
	if err != nil {
		return nil, err
	}

	// 2. If OAuth account found, just update tokens
	if user != nil {
		acc := &authdomain.OAuthAccount{
			UserID:         user.ID,
			Provider:       info.Provider,
			ProviderUserID: info.ProviderUserID,
			AccessToken:    token.AccessToken,
			RefreshToken:   token.RefreshToken,
		}
		if !token.Expiry.IsZero() {
			acc.ExpiresAt = &token.Expiry
		}
		_ = s.repo.UpdateOAuthAccount(ctx, acc)
		return user, nil
	}

	// 3. Email match — link to existing user
	if info.Email != nil {
		user, err = s.repo.FindUserByEmail(ctx, *info.Email)
		if err != nil {
			return nil, err
		}
	}

	// 4. Create new user
	if user == nil {
		newUser := &userdomain.User{
			Name:     info.Name,
			Email:    info.Email,
			IsActive: true,
			IsGuest:  false,
		}
		if info.AvatarURL != nil {
			newUser.CurrentAvatarURL = info.AvatarURL
		}

		user, err = s.repo.CreateUser(ctx, newUser)
		if err != nil {
			return nil, err
		}

		if err := s.repo.AssignRole(ctx, user.ID, "customer"); err != nil {
			return nil, fmt.Errorf("assign role: %w", err)
		}
	}

	// 5. Link OAuth account
	acc := &authdomain.OAuthAccount{
		UserID:         user.ID,
		Provider:       info.Provider,
		ProviderUserID: info.ProviderUserID,
		AccessToken:    token.AccessToken,
		RefreshToken:   token.RefreshToken,
	}
	if !token.Expiry.IsZero() {
		acc.ExpiresAt = &token.Expiry
	}
	if err := s.repo.FindOrCreateOAuthAccount(ctx, acc); err != nil {
		return nil, fmt.Errorf("link oauth account: %w", err)
	}

	return user, nil
}

// -- provider-specific response shapes --

type googleUserInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture string `json:"picture"`
}

type facebookUserInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type instagramUserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

func fetchJSON[T any](client *http.Client, url string, transform func(T) *authdomain.OAuthUserInfo) (*authdomain.OAuthUserInfo, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("oauth userinfo request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read oauth response: %w", err)
	}

	var result T
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse oauth response: %w", err)
	}

	return transform(result), nil
}
