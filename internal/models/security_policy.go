package models

import (
	"time"
)

// SecurityPolicy defines expiry and inactivity rules applied to users.
type SecurityPolicy struct {
	ID                     string    `json:"id"`
	Name                   string    `json:"name"`
	Description            string    `json:"description"`
	AccountExpiryDays      int       `json:"account_expiry_days"`
	PasswordExpiryDays     int       `json:"password_expiry_days"`
	IdleTimeoutMinutes     int       `json:"idle_timeout_minutes"`
	InactivityLockDays     int       `json:"inactivity_lock_days"`
	MaxLoginAttempts       int       `json:"max_login_attempts"`
	LockoutDurationMinutes int       `json:"lockout_duration_minutes"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// CreateSecurityPolicyRequest is the payload for creating a security policy.
type CreateSecurityPolicyRequest struct {
	Name                   string `json:"name"`
	Description            string `json:"description"`
	AccountExpiryDays      int    `json:"account_expiry_days"`
	PasswordExpiryDays     int    `json:"password_expiry_days"`
	IdleTimeoutMinutes     int    `json:"idle_timeout_minutes"`
	InactivityLockDays     int    `json:"inactivity_lock_days"`
	MaxLoginAttempts       int    `json:"max_login_attempts"`
	LockoutDurationMinutes int    `json:"lockout_duration_minutes"`
}

// UpdateSecurityPolicyRequest is the payload for updating a security policy.
type UpdateSecurityPolicyRequest struct {
	Name                   *string `json:"name,omitempty"`
	Description            *string `json:"description,omitempty"`
	AccountExpiryDays      *int    `json:"account_expiry_days,omitempty"`
	PasswordExpiryDays     *int    `json:"password_expiry_days,omitempty"`
	IdleTimeoutMinutes     *int    `json:"idle_timeout_minutes,omitempty"`
	InactivityLockDays     *int    `json:"inactivity_lock_days,omitempty"`
	MaxLoginAttempts       *int    `json:"max_login_attempts,omitempty"`
	LockoutDurationMinutes *int    `json:"lockout_duration_minutes,omitempty"`
}

// UserSecurityPolicy links a security policy to a user.
type UserSecurityPolicy struct {
	UserID           string    `json:"user_id"`
	SecurityPolicyID string    `json:"security_policy_id"`
	CreatedAt        time.Time `json:"created_at"`
}

// LinkPolicyRequest binds a security policy to a user.
type LinkPolicyRequest struct {
	SecurityPolicyID string `json:"security_policy_id"`
}
