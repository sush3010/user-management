package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/models"
)

// SecurityPolicyRepository handles security policy persistence.
type SecurityPolicyRepository struct {
	pool *pgxpool.Pool
}

// NewSecurityPolicyRepository creates a new SecurityPolicyRepository.
func NewSecurityPolicyRepository(pool *pgxpool.Pool) *SecurityPolicyRepository {
	return &SecurityPolicyRepository{pool: pool}
}

// Create inserts a new security policy.
func (r *SecurityPolicyRepository) Create(ctx context.Context, sp *models.SecurityPolicy) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.Create")
	defer span.End()
	span.SetAttributes(attribute.String("policy.name", sp.Name))

	query := `INSERT INTO security_policies
		(id, name, description, account_expiry_days, password_expiry_days,
		 idle_timeout_minutes, inactivity_lock_days, max_login_attempts,
		 lockout_duration_minutes, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`

	_, err := r.pool.Exec(ctx, query,
		sp.ID, sp.Name, sp.Description,
		sp.AccountExpiryDays, sp.PasswordExpiryDays,
		sp.IdleTimeoutMinutes, sp.InactivityLockDays,
		sp.MaxLoginAttempts, sp.LockoutDurationMinutes,
		sp.CreatedAt, sp.UpdatedAt)
	return err
}

// GetByID fetches a security policy by ID.
func (r *SecurityPolicyRepository) GetByID(ctx context.Context, id string) (*models.SecurityPolicy, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.GetByID")
	defer span.End()

	var sp models.SecurityPolicy
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, description, account_expiry_days, password_expiry_days,
		 idle_timeout_minutes, inactivity_lock_days, max_login_attempts,
		 lockout_duration_minutes, created_at, updated_at
		 FROM security_policies WHERE id = $1`, id,
	).Scan(&sp.ID, &sp.Name, &sp.Description,
		&sp.AccountExpiryDays, &sp.PasswordExpiryDays,
		&sp.IdleTimeoutMinutes, &sp.InactivityLockDays,
		&sp.MaxLoginAttempts, &sp.LockoutDurationMinutes,
		&sp.CreatedAt, &sp.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &sp, nil
}

// List returns a paginated list of security policies.
func (r *SecurityPolicyRepository) List(ctx context.Context, page, pageSize int) ([]models.SecurityPolicy, int64, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.List")
	defer span.End()

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM security_policies`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, description, account_expiry_days, password_expiry_days,
		 idle_timeout_minutes, inactivity_lock_days, max_login_attempts,
		 lockout_duration_minutes, created_at, updated_at
		 FROM security_policies ORDER BY name LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var policies []models.SecurityPolicy
	for rows.Next() {
		var sp models.SecurityPolicy
		if err := rows.Scan(&sp.ID, &sp.Name, &sp.Description,
			&sp.AccountExpiryDays, &sp.PasswordExpiryDays,
			&sp.IdleTimeoutMinutes, &sp.InactivityLockDays,
			&sp.MaxLoginAttempts, &sp.LockoutDurationMinutes,
			&sp.CreatedAt, &sp.UpdatedAt); err != nil {
			return nil, 0, err
		}
		policies = append(policies, sp)
	}
	return policies, total, nil
}

// Update modifies a security policy.
func (r *SecurityPolicyRepository) Update(ctx context.Context, sp *models.SecurityPolicy) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.Update")
	defer span.End()

	tag, err := r.pool.Exec(ctx,
		`UPDATE security_policies SET name=$1, description=$2,
		 account_expiry_days=$3, password_expiry_days=$4,
		 idle_timeout_minutes=$5, inactivity_lock_days=$6,
		 max_login_attempts=$7, lockout_duration_minutes=$8,
		 updated_at=NOW() WHERE id=$9`,
		sp.Name, sp.Description,
		sp.AccountExpiryDays, sp.PasswordExpiryDays,
		sp.IdleTimeoutMinutes, sp.InactivityLockDays,
		sp.MaxLoginAttempts, sp.LockoutDurationMinutes,
		sp.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("security policy not found: %s", sp.ID)
	}
	return nil
}

// Delete removes a security policy by ID.
func (r *SecurityPolicyRepository) Delete(ctx context.Context, id string) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.Delete")
	defer span.End()

	tag, err := r.pool.Exec(ctx, `DELETE FROM security_policies WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("security policy not found: %s", id)
	}
	return nil
}

// LinkPolicyToUser binds a security policy to a user.
func (r *SecurityPolicyRepository) LinkPolicyToUser(ctx context.Context, userID, policyID string) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.LinkPolicyToUser")
	defer span.End()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_security_policies (user_id, security_policy_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, policyID)
	return err
}

// UnlinkPolicyFromUser unbinds a security policy from a user.
func (r *SecurityPolicyRepository) UnlinkPolicyFromUser(ctx context.Context, userID, policyID string) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.UnlinkPolicyFromUser")
	defer span.End()

	tag, err := r.pool.Exec(ctx,
		`DELETE FROM user_security_policies WHERE user_id = $1 AND security_policy_id = $2`,
		userID, policyID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user-policy link not found")
	}
	return nil
}

// GetPoliciesForUser returns all security policies for a user.
func (r *SecurityPolicyRepository) GetPoliciesForUser(ctx context.Context, userID string) ([]models.SecurityPolicy, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyRepository.GetPoliciesForUser")
	defer span.End()

	rows, err := r.pool.Query(ctx,
		`SELECT sp.id, sp.name, sp.description, sp.account_expiry_days, sp.password_expiry_days,
		 sp.idle_timeout_minutes, sp.inactivity_lock_days, sp.max_login_attempts,
		 sp.lockout_duration_minutes, sp.created_at, sp.updated_at
		 FROM security_policies sp
		 INNER JOIN user_security_policies usp ON sp.id = usp.security_policy_id
		 WHERE usp.user_id = $1 ORDER BY sp.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var policies []models.SecurityPolicy
	for rows.Next() {
		var sp models.SecurityPolicy
		if err := rows.Scan(&sp.ID, &sp.Name, &sp.Description,
			&sp.AccountExpiryDays, &sp.PasswordExpiryDays,
			&sp.IdleTimeoutMinutes, &sp.InactivityLockDays,
			&sp.MaxLoginAttempts, &sp.LockoutDurationMinutes,
			&sp.CreatedAt, &sp.UpdatedAt); err != nil {
			return nil, err
		}
		policies = append(policies, sp)
	}
	return policies, nil
}
