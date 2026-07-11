package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// IdempotencyRepository stores idempotency keys for de-duplication.
type IdempotencyRepository struct {
	pool *pgxpool.Pool
}

// NewIdempotencyRepository creates a new IdempotencyRepository.
func NewIdempotencyRepository(pool *pgxpool.Pool) *IdempotencyRepository {
	return &IdempotencyRepository{pool: pool}
}

// Lookup checks if an idempotency key has already been processed.
// Returns statusCode, responseBody, found, error.
func (r *IdempotencyRepository) Lookup(ctx context.Context, key string) (int, []byte, bool, error) {
	ctx, span := tracer.Start(ctx, "IdempotencyRepository.Lookup")
	defer span.End()

	var statusCode int
	var body []byte
	err := r.pool.QueryRow(ctx,
		`SELECT status_code, response_body FROM idempotency_keys WHERE idempotency_key = $1`, key,
	).Scan(&statusCode, &body)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return 0, nil, false, nil
		}
		return 0, nil, false, err
	}
	return statusCode, body, true, nil
}

// Store saves an idempotency key with the associated response.
func (r *IdempotencyRepository) Store(ctx context.Context, key string, statusCode int, body []byte) error {
	ctx, span := tracer.Start(ctx, "IdempotencyRepository.Store")
	defer span.End()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO idempotency_keys (idempotency_key, status_code, response_body) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		key, statusCode, body)
	return err
}
