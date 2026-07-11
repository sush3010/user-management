package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"golang.org/x/crypto/bcrypt"

	"user-management/internal/config"
)

var tracer = otel.Tracer("database")

// PostgresDB wraps a pgx connection pool.
type PostgresDB struct {
	Pool *pgxpool.Pool
}

// NewPostgresDB creates a connection pool and runs migrations.
func NewPostgresDB(ctx context.Context, cfg config.DatabaseConfig) (*PostgresDB, error) {
	ctx, span := tracer.Start(ctx, "database.Connect")
	defer span.End()

	span.SetAttributes(attribute.String("db.host", cfg.Host), attribute.String("db.name", cfg.DBName))

	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}
	poolCfg.MaxConns = int32(cfg.MaxConns)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect to db: %w", err)
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	db := &PostgresDB{Pool: pool}
	if err = db.runMigrations(ctx); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return db, nil
}

// Close shuts down the connection pool.
func (db *PostgresDB) Close() {
	db.Pool.Close()
}

// runMigrations creates the required tables if they do not exist.
func (db *PostgresDB) runMigrations(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "database.RunMigrations")
	defer span.End()

	ddl := `
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";

	CREATE TABLE IF NOT EXISTS users (
		id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		username      VARCHAR(128) NOT NULL UNIQUE,
		email         VARCHAR(256) NOT NULL UNIQUE,
		hashed_password TEXT NOT NULL,
		first_name    VARCHAR(128) NOT NULL DEFAULT '',
		last_name     VARCHAR(128) NOT NULL DEFAULT '',
		is_active     BOOLEAN NOT NULL DEFAULT TRUE,
		last_login_at   TIMESTAMPTZ,
		last_activity_at TIMESTAMPTZ,
		password_set_at  TIMESTAMPTZ DEFAULT NOW(),
		expires_at       TIMESTAMPTZ,
		created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS roles (
		id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name        VARCHAR(128) NOT NULL UNIQUE,
		description TEXT NOT NULL DEFAULT '',
		created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS user_roles (
		user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		role_id    UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (user_id, role_id)
	);

	CREATE TABLE IF NOT EXISTS security_policies (
		id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name                    VARCHAR(128) NOT NULL UNIQUE,
		description             TEXT NOT NULL DEFAULT '',
		account_expiry_days     INT NOT NULL DEFAULT 0,
		password_expiry_days    INT NOT NULL DEFAULT 90,
		idle_timeout_minutes    INT NOT NULL DEFAULT 30,
		inactivity_lock_days    INT NOT NULL DEFAULT 30,
		max_login_attempts      INT NOT NULL DEFAULT 5,
		lockout_duration_minutes INT NOT NULL DEFAULT 15,
		created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS user_security_policies (
		user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		security_policy_id UUID NOT NULL REFERENCES security_policies(id) ON DELETE CASCADE,
		created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		PRIMARY KEY (user_id, security_policy_id)
	);

	CREATE TABLE IF NOT EXISTS refresh_tokens (
		id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		token_hash TEXT NOT NULL UNIQUE,
		expires_at TIMESTAMPTZ NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS idempotency_keys (
		idempotency_key VARCHAR(256) PRIMARY KEY,
		status_code     INT NOT NULL,
		response_body   BYTEA,
		created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	`

	_, err := db.Pool.Exec(ctx, ddl)
	return err
}

// SeedDefaultData creates default admin user and role if they don't exist.
func (db *PostgresDB) SeedDefaultData(ctx context.Context) error {
	ctx, span := tracer.Start(ctx, "database.SeedDefaultData")
	defer span.End()

	// Create admin role if it doesn't exist
	roleQuery := `
		INSERT INTO roles (name, description) 
		VALUES ('admin', 'Administrator role with full permissions')
		ON CONFLICT (name) DO NOTHING;
	`
	if _, err := db.Pool.Exec(ctx, roleQuery); err != nil {
		return fmt.Errorf("create admin role: %w", err)
	}

	// Check if default user already exists
	checkUserQuery := `SELECT id FROM users WHERE username = 'sushant'`
	var userID string
	err := db.Pool.QueryRow(ctx, checkUserQuery).Scan(&userID)
	if err == nil {
		// User already exists, skip creation
		return nil
	}

	// Hash the password (using bcrypt with cost 10)
	hashedPassword := hashPassword("sush206")

	now := time.Now().UTC()

	// Create default user
	createUserQuery := `
		INSERT INTO users (username, email, hashed_password, first_name, last_name, is_active, password_set_at, created_at, updated_at)
		VALUES ('sushant', 'sushant@example.com', $1, 'Sushant', 'Kumar', true, $2, $3, $4)
		RETURNING id;
	`

	var newUserID string
	err = db.Pool.QueryRow(ctx, createUserQuery, hashedPassword, now, now, now).Scan(&newUserID)
	if err != nil {
		return fmt.Errorf("create default user: %w", err)
	}

	// Get admin role ID
	var roleID string
	getRoleQuery := `SELECT id FROM roles WHERE name = 'admin' LIMIT 1`
	err = db.Pool.QueryRow(ctx, getRoleQuery).Scan(&roleID)
	if err != nil {
		return fmt.Errorf("get admin role: %w", err)
	}

	// Assign admin role to user
	assignRoleQuery := `
		INSERT INTO user_roles (user_id, role_id, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, role_id) DO NOTHING;
	`
	if _, err := db.Pool.Exec(ctx, assignRoleQuery, newUserID, roleID, now); err != nil {
		return fmt.Errorf("assign admin role: %w", err)
	}

	fmt.Println("✅ Default admin user created: username=sushant, password=sush206")
	return nil
}

// hashPassword hashes a password using bcrypt (simplified for seeding)
func hashPassword(password string) string {
	// Using bcrypt cost of 10 for consistency with the application
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), 10)
	return string(hashed)
}
