package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	authdomain "github.com/jayedbinnazir/user-management/internal/auth/domain"
	userdomain "github.com/jayedbinnazir/user-management/internal/user/domain"
)

type AuthRepository interface {
	FindUserByEmail(ctx context.Context, email string) (*userdomain.User, error)
	FindUserByID(ctx context.Context, id int64) (*userdomain.User, error)
	FindUserByOAuth(ctx context.Context, provider authdomain.OAuthProvider, providerUserID string) (*userdomain.User, error)
	CreateUser(ctx context.Context, user *userdomain.User) (*userdomain.User, error)
	GetUserRoles(ctx context.Context, userID int64) ([]string, error)
	AssignRole(ctx context.Context, userID int64, roleName string) error
	FindOrCreateOAuthAccount(ctx context.Context, acc *authdomain.OAuthAccount) error
	UpdateOAuthAccount(ctx context.Context, acc *authdomain.OAuthAccount) error
	FindRoleIDByName(ctx context.Context, name string) (int64, error)
}

type postgresAuthRepository struct {
	db *sql.DB
}

func NewPostgresAuthRepository(db *sql.DB) AuthRepository {
	return &postgresAuthRepository{db: db}
}

func (r *postgresAuthRepository) FindUserByEmail(ctx context.Context, email string) (*userdomain.User, error) {
	query := `
		SELECT id, name, email, password_hash, current_avatar_url, is_active, is_guest, created_at, updated_at
		FROM users WHERE email = $1 AND is_guest = FALSE`

	u := &userdomain.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash,
		&u.CurrentAvatarURL, &u.IsActive, &u.IsGuest,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return u, nil
}

func (r *postgresAuthRepository) FindUserByID(ctx context.Context, id int64) (*userdomain.User, error) {
	query := `
		SELECT id, name, email, password_hash, current_avatar_url, is_active, is_guest, created_at, updated_at
		FROM users WHERE id = $1`

	u := &userdomain.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash,
		&u.CurrentAvatarURL, &u.IsActive, &u.IsGuest,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return u, nil
}

func (r *postgresAuthRepository) FindUserByOAuth(ctx context.Context, provider authdomain.OAuthProvider, providerUserID string) (*userdomain.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.password_hash, u.current_avatar_url, u.is_active, u.is_guest, u.created_at, u.updated_at
		FROM users u
		INNER JOIN oauth_accounts oa ON oa.user_id = u.id
		WHERE oa.provider = $1 AND oa.provider_user_id = $2`

	u := &userdomain.User{}
	err := r.db.QueryRowContext(ctx, query, string(provider), providerUserID).Scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash,
		&u.CurrentAvatarURL, &u.IsActive, &u.IsGuest,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find user by oauth: %w", err)
	}
	return u, nil
}

func (r *postgresAuthRepository) CreateUser(ctx context.Context, user *userdomain.User) (*userdomain.User, error) {
	query := `
		INSERT INTO users (name, email, password_hash, current_avatar_url, is_active, is_guest)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`

	err := r.db.QueryRowContext(ctx, query,
		user.Name, user.Email, user.PasswordHash,
		user.CurrentAvatarURL, user.IsActive, user.IsGuest,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

func (r *postgresAuthRepository) GetUserRoles(ctx context.Context, userID int64) ([]string, error) {
	query := `
		SELECT ro.name FROM roles ro
		INNER JOIN user_role ur ON ur.role_id = ro.id
		WHERE ur.user_id = $1`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get user roles: %w", err)
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		roles = append(roles, name)
	}
	return roles, rows.Err()
}

func (r *postgresAuthRepository) FindRoleIDByName(ctx context.Context, name string) (int64, error) {
	var id int64
	err := r.db.QueryRowContext(ctx, `SELECT id FROM roles WHERE name = $1`, name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("role not found: %s", name)
	}
	return id, err
}

func (r *postgresAuthRepository) AssignRole(ctx context.Context, userID int64, roleName string) error {
	roleID, err := r.FindRoleIDByName(ctx, roleName)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO user_role (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, roleID,
	)
	return err
}

func (r *postgresAuthRepository) FindOrCreateOAuthAccount(ctx context.Context, acc *authdomain.OAuthAccount) error {
	query := `
		INSERT INTO oauth_accounts (user_id, provider, provider_user_id, access_token, refresh_token, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (provider, provider_user_id) DO UPDATE
		SET access_token = EXCLUDED.access_token,
		    refresh_token = EXCLUDED.refresh_token,
		    expires_at    = EXCLUDED.expires_at,
		    updated_at    = NOW()
		RETURNING id, created_at, updated_at`

	var expiresAt *time.Time
	if acc.ExpiresAt != nil {
		expiresAt = acc.ExpiresAt
	}

	return r.db.QueryRowContext(ctx, query,
		acc.UserID, string(acc.Provider), acc.ProviderUserID,
		acc.AccessToken, acc.RefreshToken, expiresAt,
	).Scan(&acc.ID, &acc.CreatedAt, &acc.UpdatedAt)
}

func (r *postgresAuthRepository) UpdateOAuthAccount(ctx context.Context, acc *authdomain.OAuthAccount) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE oauth_accounts
		SET access_token = $1, refresh_token = $2, expires_at = $3, updated_at = NOW()
		WHERE provider = $4 AND provider_user_id = $5`,
		acc.AccessToken, acc.RefreshToken, acc.ExpiresAt,
		string(acc.Provider), acc.ProviderUserID,
	)
	return err
}
