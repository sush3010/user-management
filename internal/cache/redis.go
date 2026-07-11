package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/config"
)

var tracer = otel.Tracer("cache")

// RedisCache wraps a Redis client for caching.
type RedisCache struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisCache connects to Redis and pings.
func NewRedisCache(ctx context.Context, cfg config.RedisConfig) (*RedisCache, error) {
	ctx, span := tracer.Start(ctx, "cache.Connect")
	defer span.End()

	span.SetAttributes(attribute.String("redis.addr", cfg.Addr))

	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &RedisCache{client: rdb, ttl: cfg.CacheTTL}, nil
}

// Set stores a value with the default TTL.
func (c *RedisCache) Set(ctx context.Context, key string, value []byte) error {
	ctx, span := tracer.Start(ctx, "cache.Set")
	defer span.End()
	span.SetAttributes(attribute.String("cache.key", key))

	return c.client.Set(ctx, key, value, c.ttl).Err()
}

// Get retrieves a cached value. Returns empty bytes and nil error on cache miss.
func (c *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
	ctx, span := tracer.Start(ctx, "cache.Get")
	defer span.End()
	span.SetAttributes(attribute.String("cache.key", key))

	val, err := c.client.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	return val, err
}

// Delete removes a cached key.
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	ctx, span := tracer.Start(ctx, "cache.Delete")
	defer span.End()
	span.SetAttributes(attribute.String("cache.key", key))

	return c.client.Del(ctx, key).Err()
}

// SetWithTTL stores a value with a custom TTL.
func (c *RedisCache) SetWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	ctx, span := tracer.Start(ctx, "cache.SetWithTTL")
	defer span.End()
	span.SetAttributes(attribute.String("cache.key", key))

	return c.client.Set(ctx, key, value, ttl).Err()
}

// Close shuts down the Redis client.
func (c *RedisCache) Close() error {
	return c.client.Close()
}
