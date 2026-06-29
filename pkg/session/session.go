package session

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const keyPrefix = "session:"

// Session is stored in Redis and transported via cookie (web) or
// Authorization: Bearer header (mobile). Guest sessions have UserID == nil.
type Session struct {
	ID        string    `json:"id"`
	UserID    *int64    `json:"user_id,omitempty"`
	Email     string    `json:"email,omitempty"`
	Roles     []string  `json:"roles,omitempty"`
	IsGuest   bool      `json:"is_guest"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *Session) IsAuthenticated() bool {
	return !s.IsGuest && s.UserID != nil
}

func (s *Session) HasRole(role string) bool {
	for _, r := range s.Roles {
		if r == role {
			return true
		}
	}
	return false
}

type Config struct {
	CookieName string
	MaxAge     int // seconds
	Secure     bool
	HTTPOnly   bool
	SameSite   string
	Domain     string
}

type Store struct {
	redis  *redis.Client
	config Config
}

func NewStore(client *redis.Client, cfg Config) *Store {
	return &Store{redis: client, config: cfg}
}

func (s *Store) Config() Config {
	return s.config
}

func (s *Store) Create(ctx context.Context, sess *Session) error {
	if sess.ID == "" {
		sess.ID = uuid.NewString()
	}
	sess.CreatedAt = time.Now()
	sess.ExpiresAt = time.Now().Add(time.Duration(s.config.MaxAge) * time.Second)

	data, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("session marshal: %w", err)
	}

	ttl := time.Duration(s.config.MaxAge) * time.Second
	return s.redis.Set(ctx, keyPrefix+sess.ID, data, ttl).Err()
}

func (s *Store) Get(ctx context.Context, id string) (*Session, error) {
	data, err := s.redis.Get(ctx, keyPrefix+id).Bytes()
	if err == redis.Nil {
		return nil, nil // session not found
	}
	if err != nil {
		return nil, fmt.Errorf("session get: %w", err)
	}

	var sess Session
	if err := json.Unmarshal(data, &sess); err != nil {
		return nil, fmt.Errorf("session unmarshal: %w", err)
	}
	return &sess, nil
}

func (s *Store) Update(ctx context.Context, sess *Session) error {
	data, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("session marshal: %w", err)
	}

	ttl := time.Until(sess.ExpiresAt)
	if ttl <= 0 {
		ttl = time.Duration(s.config.MaxAge) * time.Second
	}
	return s.redis.Set(ctx, keyPrefix+sess.ID, data, ttl).Err()
}

func (s *Store) Delete(ctx context.Context, id string) error {
	return s.redis.Del(ctx, keyPrefix+id).Err()
}

// SaveOAuthState stores a short-lived CSRF state token for OAuth flows.
func (s *Store) SaveOAuthState(ctx context.Context, state, provider string) error {
	return s.redis.Set(ctx, "oauth_state:"+state, provider, 10*time.Minute).Err()
}

// ConsumeOAuthState validates and deletes the state in one atomic operation.
func (s *Store) ConsumeOAuthState(ctx context.Context, state string) (provider string, err error) {
	provider, err = s.redis.GetDel(ctx, "oauth_state:"+state).Result()
	if err == redis.Nil {
		return "", fmt.Errorf("invalid or expired oauth state")
	}
	return provider, err
}
