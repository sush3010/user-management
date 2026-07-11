package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the microservice.
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	JWT       JWTConfig
	Kafka     KafkaConfig
	Telemetry TelemetryConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int
}

// RedisConfig holds Redis connection settings.
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	CacheTTL time.Duration
}

// JWTConfig holds JWT signing configuration.
type JWTConfig struct {
	SecretKey          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
	Issuer             string
}

// KafkaConfig holds Kafka broker configuration.
type KafkaConfig struct {
	Brokers       []string
	ConsumerGroup string
	TopicPrefix   string
}

// TelemetryConfig holds OpenTelemetry exporter settings.
type TelemetryConfig struct {
	Enabled      bool
	ExporterAddr string
	ServiceName  string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         envOrDefault("SERVER_PORT", "8080"),
			ReadTimeout:  envDurationOrDefault("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout: envDurationOrDefault("SERVER_WRITE_TIMEOUT", 15*time.Second),
		},
		Database: DatabaseConfig{
			Host:     envOrDefault("DB_HOST", "localhost"),
			Port:     envOrDefault("DB_PORT", "5432"),
			User:     envOrDefault("DB_USER", "usermgmt"),
			Password: envOrDefault("DB_PASSWORD", ""),
			DBName:   envOrDefault("DB_NAME", "usermanagement"),
			SSLMode:  envOrDefault("DB_SSL_MODE", "disable"),
			MaxConns: envIntOrDefault("DB_MAX_CONNS", 20),
		},
		Redis: RedisConfig{
			Addr:     envOrDefault("REDIS_ADDR", "localhost:6379"),
			Password: envOrDefault("REDIS_PASSWORD", ""),
			DB:       envIntOrDefault("REDIS_DB", 0),
			CacheTTL: envDurationOrDefault("REDIS_CACHE_TTL", 10*time.Minute),
		},
		JWT: JWTConfig{
			SecretKey:          envOrDefault("JWT_SECRET_KEY", ""),
			AccessTokenExpiry:  envDurationOrDefault("JWT_ACCESS_EXPIRY", 30*time.Minute),
			RefreshTokenExpiry: envDurationOrDefault("JWT_REFRESH_EXPIRY", 7*24*time.Hour),
			Issuer:             envOrDefault("JWT_ISSUER", "user-management-svc"),
		},
		Kafka: KafkaConfig{
			Brokers:       envSliceOrDefault("KAFKA_BROKERS", []string{"localhost:9092"}),
			ConsumerGroup: envOrDefault("KAFKA_CONSUMER_GROUP", "user-mgmt-group"),
			TopicPrefix:   envOrDefault("KAFKA_TOPIC_PREFIX", "usermgmt"),
		},
		Telemetry: TelemetryConfig{
			Enabled:      envBoolOrDefault("OTEL_ENABLED", false),
			ExporterAddr: envOrDefault("OTEL_EXPORTER_ADDR", "localhost:4317"),
			ServiceName:  envOrDefault("OTEL_SERVICE_NAME", "user-management"),
		},
	}
}

// DSN returns the PostgreSQL connection string.
func (d *DatabaseConfig) DSN() string {
	return "postgres://" + d.User + ":" + d.Password +
		"@" + d.Host + ":" + d.Port +
		"/" + d.DBName + "?sslmode=" + d.SSLMode
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envBoolOrDefault(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func envDurationOrDefault(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func envSliceOrDefault(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		var result []string
		start := 0
		for i := 0; i < len(v); i++ {
			if v[i] == ',' {
				token := v[start:i]
				if token != "" {
					result = append(result, token)
				}
				start = i + 1
			}
		}
		token := v[start:]
		if token != "" {
			result = append(result, token)
		}
		if len(result) > 0 {
			return result
		}
	}
	return fallback
}
