package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/models"
)

// RoleRepository handles role persistence operations.
type RoleRepository struct {
	pool *pgxpool.Pool
}

// NewRoleRepository creates a new RoleRepository.
func NewRoleRepository(pool *pgxpool.Pool) *RoleRepository {
	return &RoleRepository{pool: pool}
}

// Create inserts a new role.
func (r *RoleRepository) Create(ctx context.Context, role *models.Role) error {
	ctx, span := tracer.Start(ctx, "RoleRepository.Create")
	defer span.End()
	span.SetAttributes(attribute.String("role.name", role.Name))

	query := `INSERT INTO roles (id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)`
	_, err := r.pool.Exec(ctx, query,
		role.ID, role.Name, role.Description, role.CreatedAt, role.UpdatedAt)
	return err
}

// GetByID returns a role by ID.
func (r *RoleRepository) GetByID(ctx context.Context, id string) (*models.Role, error) {
	ctx, span := tracer.Start(ctx, "RoleRepository.GetByID")
	defer span.End()

	var role models.Role
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, created_at, updated_at FROM roles WHERE id = $1`, id,
	).Scan(&role.ID, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// List returns a paginated list of roles.
func (r *RoleRepository) List(ctx context.Context, page, pageSize int) ([]models.Role, int64, error) {
	ctx, span := tracer.Start(ctx, "RoleRepository.List")
	defer span.End()

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM roles`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, created_at, updated_at FROM roles ORDER BY name LIMIT $1 OFFSET $2`,
		pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, 0, err
		}
		roles = append(roles, role)
	}
	return roles, total, nil
}

// Update modifies a role.
func (r *RoleRepository) Update(ctx context.Context, role *models.Role) error {
	ctx, span := tracer.Start(ctx, "RoleRepository.Update")
	defer span.End()

	tag, err := r.pool.Exec(ctx,
		`UPDATE roles SET name=$1, description=$2, updated_at=NOW() WHERE id=$3`,
		role.Name, role.Description, role.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("role not found: %s", role.ID)
	}
	return nil
}

// Delete removes a role by ID.
func (r *RoleRepository) Delete(ctx context.Context, id string) error {
	ctx, span := tracer.Start(ctx, "RoleRepository.Delete")
	defer span.End()

	tag, err := r.pool.Exec(ctx, `DELETE FROM roles WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("role not found: %s", id)
	}
	return nil
}

// AssignRoleToUser links a role to a user.
func (r *RoleRepository) AssignRoleToUser(ctx context.Context, userID, roleID string) error {
	ctx, span := tracer.Start(ctx, "RoleRepository.AssignRoleToUser")
	defer span.End()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, roleID)
	return err
}

// RemoveRoleFromUser unlinks a role from a user.
func (r *RoleRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	ctx, span := tracer.Start(ctx, "RoleRepository.RemoveRoleFromUser")
	defer span.End()

	tag, err := r.pool.Exec(ctx,
		`DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`, userID, roleID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user-role link not found")
	}
	return nil
}

// GetRolesForUser returns all roles assigned to a user.
func (r *RoleRepository) GetRolesForUser(ctx context.Context, userID string) ([]models.Role, error) {
	ctx, span := tracer.Start(ctx, "RoleRepository.GetRolesForUser")
	defer span.End()

	rows, err := r.pool.Query(ctx,
		`SELECT r.id, r.name, r.description, r.created_at, r.updated_at
		 FROM roles r INNER JOIN user_roles ur ON r.id = ur.role_id
		 WHERE ur.user_id = $1 ORDER BY r.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []models.Role
	for rows.Next() {
		var role models.Role
		if err := rows.Scan(&role.ID, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, nil
}
