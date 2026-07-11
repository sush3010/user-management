package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"

	"user-management/internal/config"
	"user-management/internal/repository"
)

var tracer = otel.Tracer("auth")

// Claims represents the JWT custom claims.
type Claims struct {
	UserID   string   `json:"user_id"`
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	jwt.RegisteredClaims
}

// JWTService handles token generation and validation.
type JWTService struct {
	cfg       config.JWTConfig
	tokenRepo *repository.TokenRepository
}

// NewJWTService creates a new JWTService.
func NewJWTService(cfg config.JWTConfig, tokenRepo *repository.TokenRepository) *JWTService {
	return &JWTService{cfg: cfg, tokenRepo: tokenRepo}
}

// GenerateAccessToken creates a signed JWT access token.
func (s *JWTService) GenerateAccessToken(ctx context.Context, userID, username string, roles []string) (string, int64, error) {
	ctx, span := tracer.Start(ctx, "JWTService.GenerateAccessToken")
	defer span.End()

	now := time.Now().UTC()
	expiresAt := now.Add(s.cfg.AccessTokenExpiry)
	expiresIn := int64(s.cfg.AccessTokenExpiry.Seconds())

	claims := &Claims{
		UserID:   userID,
		Username: username,
		Roles:    roles,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.cfg.Issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(s.cfg.SecretKey))
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}

	return signedToken, expiresIn, nil
}

// GenerateRefreshToken creates and stores a refresh token.
func (s *JWTService) GenerateRefreshToken(ctx context.Context, userID string) (string, error) {
	ctx, span := tracer.Start(ctx, "JWTService.GenerateRefreshToken")
	defer span.End()

	tokenID := uuid.New().String()
	rawToken := uuid.New().String() + uuid.New().String()
	tokenHash := hashToken(rawToken)

	expiresAt := time.Now().UTC().Add(s.cfg.RefreshTokenExpiry)

	if err := s.tokenRepo.StoreRefreshToken(ctx, tokenID, userID, tokenHash, expiresAt); err != nil {
		return "", fmt.Errorf("store refresh token: %w", err)
	}

	return rawToken, nil
}

// ValidateAccessToken parses and validates a JWT access token.
func (s *JWTService) ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error) {
	_, span := tracer.Start(ctx, "JWTService.ValidateAccessToken")
	defer span.End()

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.SecretKey), nil
	})
	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}
	return claims, nil
}

// RotateRefreshToken validates and rotates a refresh token (one-time use).
func (s *JWTService) RotateRefreshToken(ctx context.Context, rawToken string) (string, string, error) {
	ctx, span := tracer.Start(ctx, "JWTService.RotateRefreshToken")
	defer span.End()

	tokenHash := hashToken(rawToken)

	tokenID, userID, expiresAt, err := s.tokenRepo.GetRefreshTokenByHash(ctx, tokenHash)
	if err != nil {
		return "", "", fmt.Errorf("refresh token not found: %w", err)
	}

	if time.Now().UTC().After(expiresAt) {
		_ = s.tokenRepo.DeleteRefreshToken(ctx, tokenID)
		return "", "", fmt.Errorf("refresh token expired")
	}

	// Revoke old token
	if err := s.tokenRepo.DeleteRefreshToken(ctx, tokenID); err != nil {
		return "", "", fmt.Errorf("revoke old refresh token: %w", err)
	}

	// Issue new refresh token
	newRawToken, err := s.GenerateRefreshToken(ctx, userID)
	if err != nil {
		return "", "", err
	}

	return userID, newRawToken, nil
}

// RevokeAllForUser removes all refresh tokens for a user.
func (s *JWTService) RevokeAllForUser(ctx context.Context, userID string) error {
	return s.tokenRepo.DeleteAllRefreshTokensForUser(ctx, userID)
}

func hashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}
