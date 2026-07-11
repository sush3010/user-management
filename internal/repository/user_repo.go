package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/models"
)

var tracer = otel.Tracer("repository")

// UserRepository handles user persistence operations.
type UserRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Create inserts a new user.
func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	ctx, span := tracer.Start(ctx, "UserRepository.Create")
	defer span.End()
	span.SetAttributes(attribute.String("user.username", u.Username))

	query := `INSERT INTO users (id, username, email, hashed_password, first_name, last_name, is_active, password_set_at, expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err := r.pool.Exec(ctx, query,
		u.ID, u.Username, u.Email, u.HashedPassword,
		u.FirstName, u.LastName, u.IsActive,
		u.PasswordSetAt, u.ExpiresAt,
		u.CreatedAt, u.UpdatedAt,
	)
	return err
}

// GetByID fetches a user by primary key.
func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	ctx, span := tracer.Start(ctx, "UserRepository.GetByID")
	defer span.End()
	span.SetAttributes(attribute.String("user.id", id))

	query := `SELECT id, username, email, hashed_password, first_name, last_name, is_active,
		last_login_at, last_activity_at, password_set_at, expires_at, created_at, updated_at
		FROM users WHERE id = $1`

	return r.scanUser(r.pool.QueryRow(ctx, query, id))
}

// GetByUsername fetches a user by username.
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	ctx, span := tracer.Start(ctx, "UserRepository.GetByUsername")
	defer span.End()

	query := `SELECT id, username, email, hashed_password, first_name, last_name, is_active,
		last_login_at, last_activity_at, password_set_at, expires_at, created_at, updated_at
		FROM users WHERE username = $1`

	return r.scanUser(r.pool.QueryRow(ctx, query, username))
}

// List returns a paginated list of users.
func (r *UserRepository) List(ctx context.Context, page, pageSize int) ([]models.User, int64, error) {
	ctx, span := tracer.Start(ctx, "UserRepository.List")
	defer span.End()

	var totalCount int64
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&totalCount)
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	query := `SELECT id, username, email, hashed_password, first_name, last_name, is_active,
		last_login_at, last_activity_at, password_set_at, expires_at, created_at, updated_at
		FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	rows, err := r.pool.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		u, err := r.scanUserFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *u)
	}
	return users, totalCount, nil
}

// Update modifies an existing user.
func (r *UserRepository) Update(ctx context.Context, u *models.User) error {
	ctx, span := tracer.Start(ctx, "UserRepository.Update")
	defer span.End()

	query := `UPDATE users SET email=$1, first_name=$2, last_name=$3, is_active=$4,
		hashed_password=$5, last_login_at=$6, last_activity_at=$7,
		password_set_at=$8, expires_at=$9, updated_at=$10
		WHERE id=$11`

	tag, err := r.pool.Exec(ctx, query,
		u.Email, u.FirstName, u.LastName, u.IsActive,
		u.HashedPassword, u.LastLoginAt, u.LastActivityAt,
		u.PasswordSetAt, u.ExpiresAt, time.Now().UTC(), u.ID,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found: %s", u.ID)
	}
	return nil
}

// Delete removes a user by ID.
func (r *UserRepository) Delete(ctx context.Context, id string) error {
	ctx, span := tracer.Start(ctx, "UserRepository.Delete")
	defer span.End()

	tag, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user not found: %s", id)
	}
	return nil
}

// UpdateLastActivity updates the last_activity_at timestamp.
func (r *UserRepository) UpdateLastActivity(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET last_activity_at = NOW() WHERE id = $1`, userID)
	return err
}

// UpdateLastLogin updates the last_login_at timestamp.
func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET last_login_at = NOW(), last_activity_at = NOW() WHERE id = $1`, userID)
	return err
}

func (r *UserRepository) scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	err := row.Scan(
		&u.ID, &u.Username, &u.Email, &u.HashedPassword,
		&u.FirstName, &u.LastName, &u.IsActive,
		&u.LastLoginAt, &u.LastActivityAt, &u.PasswordSetAt,
		&u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) scanUserFromRows(rows pgx.Rows) (*models.User, error) {
	var u models.User
	err := rows.Scan(
		&u.ID, &u.Username, &u.Email, &u.HashedPassword,
		&u.FirstName, &u.LastName, &u.IsActive,
		&u.LastLoginAt, &u.LastActivityAt, &u.PasswordSetAt,
		&u.ExpiresAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
