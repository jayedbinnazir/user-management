package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jayedbinnazir/user-management/internal/role/domain"
)

type RoleRepository interface {
	FindByID(ctx context.Context, id int64) (*domain.Role, error)
	FindByName(ctx context.Context, name string) (*domain.Role, error)
	Create(ctx context.Context, role *domain.Role) (*domain.Role, error)
	Update(ctx context.Context, role *domain.Role) (*domain.Role, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*domain.Role, error)
	Count(ctx context.Context) (int64, error)
}

type postgresRoleRepository struct {
	db *sql.DB
}

func NewPostgresRoleRepository(db *sql.DB) RoleRepository {
	return &postgresRoleRepository{db: db}
}

const roleColumns = `id, name, description, created_at, updated_at`

func scanRole(scan func(dest ...any) error) (*domain.Role, error) {
	r := &domain.Role{}
	err := scan(&r.ID, &r.Name, &r.Description, &r.CreatedAt, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *postgresRoleRepository) FindByID(ctx context.Context, id int64) (*domain.Role, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+roleColumns+` FROM roles WHERE id = $1`, id,
	)
	role, err := scanRole(row.Scan)
	if err != nil {
		return nil, fmt.Errorf("role find by id: %w", err)
	}
	return role, nil
}

func (r *postgresRoleRepository) FindByName(ctx context.Context, name string) (*domain.Role, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT `+roleColumns+` FROM roles WHERE name = $1`, name,
	)
	role, err := scanRole(row.Scan)
	if err != nil {
		return nil, fmt.Errorf("role find by name: %w", err)
	}
	return role, nil
}

func (r *postgresRoleRepository) Create(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO roles (name, description)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at`,
		role.Name, role.Description,
	).Scan(&role.ID, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("role create: %w", err)
	}
	return role, nil
}

func (r *postgresRoleRepository) Update(ctx context.Context, role *domain.Role) (*domain.Role, error) {
	err := r.db.QueryRowContext(ctx, `
		UPDATE roles
		SET name = $1, description = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING updated_at`,
		role.Name, role.Description, role.ID,
	).Scan(&role.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("role update: %w", err)
	}
	return role, nil
}

func (r *postgresRoleRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM roles WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("role delete: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("role not found")
	}
	return nil
}

func (r *postgresRoleRepository) List(ctx context.Context, limit, offset int) ([]*domain.Role, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+roleColumns+` FROM roles ORDER BY name LIMIT $1 OFFSET $2`,
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("role list: %w", err)
	}
	defer rows.Close()

	var roles []*domain.Role
	for rows.Next() {
		role, err := scanRole(rows.Scan)
		if err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *postgresRoleRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM roles`).Scan(&n)
	return n, err
}
