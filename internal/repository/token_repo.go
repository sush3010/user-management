package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// TokenRepository handles refresh token storage.
type TokenRepository struct {
	pool *pgxpool.Pool
}

// NewTokenRepository creates a new TokenRepository.
func NewTokenRepository(pool *pgxpool.Pool) *TokenRepository {
	return &TokenRepository{pool: pool}
}

// StoreRefreshToken persists a hashed refresh token.
func (r *TokenRepository) StoreRefreshToken(ctx context.Context, id, userID, tokenHash string, expiresAt time.Time) error {
	ctx, span := tracer.Start(ctx, "TokenRepository.StoreRefreshToken")
	defer span.End()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at) VALUES ($1, $2, $3, $4)`,
		id, userID, tokenHash, expiresAt)
	return err
}

// GetRefreshTokenByHash looks up a refresh token by its hash.
func (r *TokenRepository) GetRefreshTokenByHash(ctx context.Context, tokenHash string) (id, userID string, expiresAt time.Time, err error) {
	ctx, span := tracer.Start(ctx, "TokenRepository.GetRefreshTokenByHash")
	defer span.End()

	err = r.pool.QueryRow(ctx,
		`SELECT id, user_id, expires_at FROM refresh_tokens WHERE token_hash = $1`, tokenHash,
	).Scan(&id, &userID, &expiresAt)
	return
}

// DeleteRefreshToken removes a refresh token by ID.
func (r *TokenRepository) DeleteRefreshToken(ctx context.Context, id string) error {
	ctx, span := tracer.Start(ctx, "TokenRepository.DeleteRefreshToken")
	defer span.End()

	_, err := r.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE id = $1`, id)
	return err
}

// DeleteAllRefreshTokensForUser removes all refresh tokens for a user.
func (r *TokenRepository) DeleteAllRefreshTokensForUser(ctx context.Context, userID string) error {
	ctx, span := tracer.Start(ctx, "TokenRepository.DeleteAllRefreshTokensForUser")
	defer span.End()

	_, err := r.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE user_id = $1`, userID)
	return err
}

// PurgeExpiredTokens removes all expired refresh tokens.
func (r *TokenRepository) PurgeExpiredTokens(ctx context.Context) (int64, error) {
	ctx, span := tracer.Start(ctx, "TokenRepository.PurgeExpiredTokens")
	defer span.End()

	tag, err := r.pool.Exec(ctx, `DELETE FROM refresh_tokens WHERE expires_at < NOW()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
