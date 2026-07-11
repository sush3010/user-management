package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/auth"
	"user-management/internal/cache"
	intkafka "user-management/internal/kafka"
	"user-management/internal/models"
	"user-management/internal/repository"
)

var tracer = otel.Tracer("service")

// UserService contains the business logic for user operations.
type UserService struct {
	userRepo   *repository.UserRepository
	roleRepo   *repository.RoleRepository
	policyRepo *repository.SecurityPolicyRepository
	cache      *cache.RedisCache
	jwtSvc     *auth.JWTService
	producer   *intkafka.Producer
}

// NewUserService creates a UserService.
func NewUserService(
	userRepo *repository.UserRepository,
	roleRepo *repository.RoleRepository,
	policyRepo *repository.SecurityPolicyRepository,
	cache *cache.RedisCache,
	jwtSvc *auth.JWTService,
	producer *intkafka.Producer,
) *UserService {
	return &UserService{
		userRepo:   userRepo,
		roleRepo:   roleRepo,
		policyRepo: policyRepo,
		cache:      cache,
		jwtSvc:     jwtSvc,
		producer:   producer,
	}
}

// CreateUser registers a new user.
func (s *UserService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.User, error) {
	ctx, span := tracer.Start(ctx, "UserService.CreateUser")
	defer span.End()
	span.SetAttributes(attribute.String("user.username", req.Username))

	hashedPw, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("validate password: %w", err)
	}

	now := time.Now().UTC()
	user := &models.User{
		ID:             uuid.New().String(),
		Username:       req.Username,
		Email:          req.Email,
		HashedPassword: hashedPw,
		FirstName:      req.FirstName,
		LastName:       req.LastName,
		IsActive:       true,
		PasswordSetAt:  &now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	// Assign role if provided.
	if req.RoleID != "" {
		if err := s.roleRepo.AssignRoleToUser(ctx, user.ID, req.RoleID); err != nil {
			return nil, fmt.Errorf("assign role: %w", err)
		}
	}

	// Publish event.
	s.publishEvent(ctx, "users", user.ID, intkafka.Event{
		Type:    "user.created",
		Payload: map[string]string{"user_id": user.ID, "username": user.Username},
	})

	return user, nil
}

// GetUser retrieves a user by ID, using cache when available.
func (s *UserService) GetUser(ctx context.Context, userID string) (*models.User, error) {
	ctx, span := tracer.Start(ctx, "UserService.GetUser")
	defer span.End()

	cacheKey := "user:" + userID

	// Try cache first.
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != nil {
		var user models.User
		if json.Unmarshal(cached, &user) == nil {
			span.SetAttributes(attribute.Bool("cache.hit", true))
			return &user, nil
		}
	}

	span.SetAttributes(attribute.Bool("cache.hit", false))

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Populate cache.
	if data, err := json.Marshal(user); err == nil {
		_ = s.cache.Set(ctx, cacheKey, data)
	}

	return user, nil
}

// ListUsers returns a paginated list.
func (s *UserService) ListUsers(ctx context.Context, page, pageSize int) ([]models.User, int64, error) {
	ctx, span := tracer.Start(ctx, "UserService.ListUsers")
	defer span.End()

	return s.userRepo.List(ctx, page, pageSize)
}

// UpdateUser modifies user fields.
func (s *UserService) UpdateUser(ctx context.Context, userID string, req models.UpdateUserRequest) (*models.User, error) {
	ctx, span := tracer.Start(ctx, "UserService.UpdateUser")
	defer span.End()

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.Email != nil {
		user.Email = *req.Email
	}
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	_ = s.cache.Delete(ctx, "user:"+userID)

	s.publishEvent(ctx, "users", user.ID, intkafka.Event{
		Type:    "user.updated",
		Payload: map[string]string{"user_id": user.ID},
	})

	return user, nil
}

// DeleteUser removes a user.
func (s *UserService) DeleteUser(ctx context.Context, userID string) error {
	ctx, span := tracer.Start(ctx, "UserService.DeleteUser")
	defer span.End()

	if err := s.jwtSvc.RevokeAllForUser(ctx, userID); err != nil {
		return fmt.Errorf("revoke tokens: %w", err)
	}

	if err := s.userRepo.Delete(ctx, userID); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, "user:"+userID)

	s.publishEvent(ctx, "users", userID, intkafka.Event{
		Type:    "user.deleted",
		Payload: map[string]string{"user_id": userID},
	})

	return nil
}

// ChangePassword updates a user's password.
func (s *UserService) ChangePassword(ctx context.Context, userID string, req models.ChangePasswordRequest) error {
	ctx, span := tracer.Start(ctx, "UserService.ChangePassword")
	defer span.End()

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := auth.VerifyPassword(user.HashedPassword, req.OldPassword); err != nil {
		return fmt.Errorf("invalid current password")
	}

	hashed, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	user.HashedPassword = hashed
	user.PasswordSetAt = &now

	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, "user:"+userID)
	return nil
}

// Login authenticates a user and returns tokens.
func (s *UserService) Login(ctx context.Context, req models.LoginRequest) (*models.TokenResponse, error) {
	ctx, span := tracer.Start(ctx, "UserService.Login")
	defer span.End()

	user, err := s.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("account is disabled")
	}

	// Check account expiry.
	if user.ExpiresAt != nil && time.Now().UTC().After(*user.ExpiresAt) {
		return nil, fmt.Errorf("account has expired")
	}

	// Check password expiry via linked policies.
	if err := s.checkPasswordExpiry(ctx, user); err != nil {
		return nil, err
	}

	// Check inactivity lock.
	if err := s.checkInactivityLock(ctx, user); err != nil {
		return nil, err
	}

	if err := auth.VerifyPassword(user.HashedPassword, req.Password); err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	_ = s.userRepo.UpdateLastLogin(ctx, user.ID)

	roles, err := s.roleRepo.GetRolesForUser(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("fetch roles: %w", err)
	}

	roleNames := make([]string, len(roles))
	for i, r := range roles {
		roleNames[i] = r.Name
	}

	accessToken, expiresIn, err := s.jwtSvc.GenerateAccessToken(ctx, user.ID, user.Username, roleNames)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.jwtSvc.GenerateRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}

// RefreshToken rotates a refresh token and issues new tokens.
func (s *UserService) RefreshToken(ctx context.Context, req models.RefreshTokenRequest) (*models.TokenResponse, error) {
	ctx, span := tracer.Start(ctx, "UserService.RefreshToken")
	defer span.End()

	userID, newRefreshToken, err := s.jwtSvc.RotateRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	roles, _ := s.roleRepo.GetRolesForUser(ctx, user.ID)
	roleNames := make([]string, len(roles))
	for i, r := range roles {
		roleNames[i] = r.Name
	}

	accessToken, expiresIn, err := s.jwtSvc.GenerateAccessToken(ctx, user.ID, user.Username, roleNames)
	if err != nil {
		return nil, err
	}

	return &models.TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    expiresIn,
	}, nil
}

// TrackActivity updates the user's last activity timestamp.
func (s *UserService) TrackActivity(ctx context.Context, userID string) {
	_ = s.userRepo.UpdateLastActivity(ctx, userID)
}

// checkPasswordExpiry verifies the user's password hasn't expired per linked policies.
func (s *UserService) checkPasswordExpiry(ctx context.Context, user *models.User) error {
	policies, err := s.policyRepo.GetPoliciesForUser(ctx, user.ID)
	if err != nil || len(policies) == 0 {
		return nil
	}

	if user.PasswordSetAt == nil {
		return nil
	}

	for _, p := range policies {
		if p.PasswordExpiryDays > 0 {
			expiryDate := user.PasswordSetAt.AddDate(0, 0, p.PasswordExpiryDays)
			if time.Now().UTC().After(expiryDate) {
				return fmt.Errorf("password has expired per policy %q; please change your password", p.Name)
			}
		}
	}

	return nil
}

// checkInactivityLock verifies the user isn't locked due to inactivity.
func (s *UserService) checkInactivityLock(ctx context.Context, user *models.User) error {
	policies, err := s.policyRepo.GetPoliciesForUser(ctx, user.ID)
	if err != nil || len(policies) == 0 {
		return nil
	}

	if user.LastActivityAt == nil {
		return nil
	}

	for _, p := range policies {
		if p.InactivityLockDays > 0 {
			lockDate := user.LastActivityAt.AddDate(0, 0, p.InactivityLockDays)
			if time.Now().UTC().After(lockDate) {
				return fmt.Errorf("account locked due to inactivity per policy %q", p.Name)
			}
		}
	}

	return nil
}

func (s *UserService) publishEvent(ctx context.Context, topic, key string, event intkafka.Event) {
	if s.producer == nil {
		return
	}
	if err := s.producer.Publish(ctx, topic, key, event); err != nil {
		log.Printf("failed to publish kafka event %s: %v", event.Type, err)
	}
}
