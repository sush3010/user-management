package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"

	"user-management/internal/cache"
	intkafka "user-management/internal/kafka"
	"user-management/internal/models"
	"user-management/internal/repository"
)

// SecurityPolicyService contains business logic for security policy operations.
type SecurityPolicyService struct {
	policyRepo *repository.SecurityPolicyRepository
	cache      *cache.RedisCache
	producer   *intkafka.Producer
}

// NewSecurityPolicyService creates a new SecurityPolicyService.
func NewSecurityPolicyService(
	policyRepo *repository.SecurityPolicyRepository,
	cache *cache.RedisCache,
	producer *intkafka.Producer,
) *SecurityPolicyService {
	return &SecurityPolicyService{policyRepo: policyRepo, cache: cache, producer: producer}
}

// CreatePolicy creates a new security policy.
func (s *SecurityPolicyService) CreatePolicy(ctx context.Context, req models.CreateSecurityPolicyRequest) (*models.SecurityPolicy, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.CreatePolicy")
	defer span.End()
	span.SetAttributes(attribute.String("policy.name", req.Name))

	now := time.Now().UTC()
	policy := &models.SecurityPolicy{
		ID:                     uuid.New().String(),
		Name:                   req.Name,
		Description:            req.Description,
		AccountExpiryDays:      req.AccountExpiryDays,
		PasswordExpiryDays:     req.PasswordExpiryDays,
		IdleTimeoutMinutes:     req.IdleTimeoutMinutes,
		InactivityLockDays:     req.InactivityLockDays,
		MaxLoginAttempts:       req.MaxLoginAttempts,
		LockoutDurationMinutes: req.LockoutDurationMinutes,
		CreatedAt:              now,
		UpdatedAt:              now,
	}

	if err := s.policyRepo.Create(ctx, policy); err != nil {
		return nil, fmt.Errorf("create policy: %w", err)
	}

	return policy, nil
}

// GetPolicy retrieves a policy by ID with caching.
func (s *SecurityPolicyService) GetPolicy(ctx context.Context, policyID string) (*models.SecurityPolicy, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.GetPolicy")
	defer span.End()

	cacheKey := "policy:" + policyID
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != nil {
		var sp models.SecurityPolicy
		if json.Unmarshal(cached, &sp) == nil {
			return &sp, nil
		}
	}

	policy, err := s.policyRepo.GetByID(ctx, policyID)
	if err != nil {
		return nil, err
	}

	if data, err := json.Marshal(policy); err == nil {
		_ = s.cache.Set(ctx, cacheKey, data)
	}

	return policy, nil
}

// ListPolicies returns a paginated list.
func (s *SecurityPolicyService) ListPolicies(ctx context.Context, page, pageSize int) ([]models.SecurityPolicy, int64, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.ListPolicies")
	defer span.End()

	return s.policyRepo.List(ctx, page, pageSize)
}

// UpdatePolicy modifies a security policy.
func (s *SecurityPolicyService) UpdatePolicy(ctx context.Context, policyID string, req models.UpdateSecurityPolicyRequest) (*models.SecurityPolicy, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.UpdatePolicy")
	defer span.End()

	policy, err := s.policyRepo.GetByID(ctx, policyID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		policy.Name = *req.Name
	}
	if req.Description != nil {
		policy.Description = *req.Description
	}
	if req.AccountExpiryDays != nil {
		policy.AccountExpiryDays = *req.AccountExpiryDays
	}
	if req.PasswordExpiryDays != nil {
		policy.PasswordExpiryDays = *req.PasswordExpiryDays
	}
	if req.IdleTimeoutMinutes != nil {
		policy.IdleTimeoutMinutes = *req.IdleTimeoutMinutes
	}
	if req.InactivityLockDays != nil {
		policy.InactivityLockDays = *req.InactivityLockDays
	}
	if req.MaxLoginAttempts != nil {
		policy.MaxLoginAttempts = *req.MaxLoginAttempts
	}
	if req.LockoutDurationMinutes != nil {
		policy.LockoutDurationMinutes = *req.LockoutDurationMinutes
	}

	if err := s.policyRepo.Update(ctx, policy); err != nil {
		return nil, err
	}

	_ = s.cache.Delete(ctx, "policy:"+policyID)
	return policy, nil
}

// DeletePolicy removes a security policy.
func (s *SecurityPolicyService) DeletePolicy(ctx context.Context, policyID string) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.DeletePolicy")
	defer span.End()

	if err := s.policyRepo.Delete(ctx, policyID); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, "policy:"+policyID)
	return nil
}

// LinkPolicyToUser binds a security policy to a user.
func (s *SecurityPolicyService) LinkPolicyToUser(ctx context.Context, userID, policyID string) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.LinkPolicyToUser")
	defer span.End()

	return s.policyRepo.LinkPolicyToUser(ctx, userID, policyID)
}

// UnlinkPolicyFromUser unbinds a security policy from a user.
func (s *SecurityPolicyService) UnlinkPolicyFromUser(ctx context.Context, userID, policyID string) error {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.UnlinkPolicyFromUser")
	defer span.End()

	return s.policyRepo.UnlinkPolicyFromUser(ctx, userID, policyID)
}

// GetPoliciesForUser returns all policies linked to a user.
func (s *SecurityPolicyService) GetPoliciesForUser(ctx context.Context, userID string) ([]models.SecurityPolicy, error) {
	ctx, span := tracer.Start(ctx, "SecurityPolicyService.GetPoliciesForUser")
	defer span.End()

	return s.policyRepo.GetPoliciesForUser(ctx, userID)
}
