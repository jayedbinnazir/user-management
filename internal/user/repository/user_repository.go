package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jayedbinnazir/user-management/internal/user/domain"
	"github.com/lib/pq"
)

type UserRepository interface {
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	Create(ctx context.Context, user *domain.User) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) (*domain.User, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int, search string) ([]*domain.User, error)
	Count(ctx context.Context, search string) (int64, error)
	AssignRoles(ctx context.Context, userID int64, roleNames []string) error
	UpdateAvatar(ctx context.Context, userID int64, storageKey, url string) error
	GetAvatarHistory(ctx context.Context, userID int64) ([]*domain.ProfilePicture, error)
}

type postgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &postgresUserRepository{db: db}
}

// userQuery selects all user fields plus roles aggregated into a postgres array.
const userQuery = `
	SELECT
		u.id, u.name, u.email, u.password_hash, u.current_avatar_url,
		u.is_active, u.is_guest, u.created_at, u.updated_at,
		COALESCE(array_agg(r.name ORDER BY r.name) FILTER (WHERE r.name IS NOT NULL), '{}') AS roles
	FROM users u
	LEFT JOIN user_role ur ON ur.user_id = u.id
	LEFT JOIN roles r      ON r.id = ur.role_id`

func scanUser(scan func(dest ...any) error) (*domain.User, error) {
	u := &domain.User{}
	var roles pq.StringArray
	err := scan(
		&u.ID, &u.Name, &u.Email, &u.PasswordHash,
		&u.CurrentAvatarURL, &u.IsActive, &u.IsGuest,
		&u.CreatedAt, &u.UpdatedAt, &roles,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	u.Roles = []string(roles)
	return u, nil
}

func (r *postgresUserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		userQuery+` WHERE u.id = $1 GROUP BY u.id`, id,
	)
	u, err := scanUser(row.Scan)
	if err != nil {
		return nil, fmt.Errorf("user find by id: %w", err)
	}
	return u, nil
}

func (r *postgresUserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.QueryRowContext(ctx,
		userQuery+` WHERE u.email = $1 AND u.is_guest = FALSE GROUP BY u.id`, email,
	)
	u, err := scanUser(row.Scan)
	if err != nil {
		return nil, fmt.Errorf("user find by email: %w", err)
	}
	return u, nil
}

func (r *postgresUserRepository) Create(ctx context.Context, user *domain.User) (*domain.User, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash, current_avatar_url, is_active, is_guest)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`,
		user.Name, user.Email, user.PasswordHash,
		user.CurrentAvatarURL, user.IsActive, user.IsGuest,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("user create: %w", err)
	}
	return user, nil
}

func (r *postgresUserRepository) Update(ctx context.Context, user *domain.User) (*domain.User, error) {
	err := r.db.QueryRowContext(ctx, `
		UPDATE users
		SET name = $1, email = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING updated_at`,
		user.Name, user.Email, user.IsActive, user.ID,
	).Scan(&user.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("user update: %w", err)
	}
	return user, nil
}

func (r *postgresUserRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("user delete: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (r *postgresUserRepository) List(ctx context.Context, limit, offset int, search string) ([]*domain.User, error) {
	query := userQuery + `
		WHERE u.is_guest = FALSE
		  AND ($3 = '' OR u.name ILIKE '%' || $3 || '%' OR u.email ILIKE '%' || $3 || '%')
		GROUP BY u.id
		ORDER BY u.created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, limit, offset, search)
	if err != nil {
		return nil, fmt.Errorf("user list: %w", err)
	}
	defer rows.Close()

	var users []*domain.User
	for rows.Next() {
		u, err := scanUser(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("user list scan: %w", err)
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *postgresUserRepository) Count(ctx context.Context, search string) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM users
		WHERE is_guest = FALSE
		  AND ($1 = '' OR name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')`,
		search,
	).Scan(&n)
	return n, err
}

func (r *postgresUserRepository) AssignRoles(ctx context.Context, userID int64, roleNames []string) error {
	for _, name := range roleNames {
		_, err := r.db.ExecContext(ctx, `
			INSERT INTO user_role (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = $2
			ON CONFLICT DO NOTHING`,
			userID, name,
		)
		if err != nil {
			return fmt.Errorf("assign role %q: %w", name, err)
		}
	}
	return nil
}

func (r *postgresUserRepository) UpdateAvatar(ctx context.Context, userID int64, storageKey, url string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Previous pictures stay — just unflag them as current
	if _, err = tx.ExecContext(ctx, `
		UPDATE user_profile_pictures SET is_current = FALSE
		WHERE user_id = $1 AND is_current = TRUE`, userID,
	); err != nil {
		return fmt.Errorf("unset current avatar: %w", err)
	}

	if _, err = tx.ExecContext(ctx, `
		INSERT INTO user_profile_pictures (user_id, storage_key, url, is_current)
		VALUES ($1, $2, $3, TRUE)`,
		userID, storageKey, url,
	); err != nil {
		return fmt.Errorf("insert profile picture: %w", err)
	}

	if _, err = tx.ExecContext(ctx, `
		UPDATE users SET current_avatar_url = $1, updated_at = NOW() WHERE id = $2`,
		url, userID,
	); err != nil {
		return fmt.Errorf("update avatar url: %w", err)
	}

	return tx.Commit()
}

func (r *postgresUserRepository) GetAvatarHistory(ctx context.Context, userID int64) ([]*domain.ProfilePicture, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, user_id, storage_key, url, is_current, created_at
		FROM user_profile_pictures
		WHERE user_id = $1
		ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("avatar history: %w", err)
	}
	defer rows.Close()

	var pics []*domain.ProfilePicture
	for rows.Next() {
		p := &domain.ProfilePicture{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.StorageKey, &p.URL, &p.IsCurrent, &p.CreatedAt); err != nil {
			return nil, err
		}
		pics = append(pics, p)
	}
	return pics, rows.Err()
}
