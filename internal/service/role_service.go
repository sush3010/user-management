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

// RoleService contains business logic for role operations.
type RoleService struct {
	roleRepo *repository.RoleRepository
	cache    *cache.RedisCache
	producer *intkafka.Producer
}

// NewRoleService creates a new RoleService.
func NewRoleService(
	roleRepo *repository.RoleRepository,
	cache *cache.RedisCache,
	producer *intkafka.Producer,
) *RoleService {
	return &RoleService{roleRepo: roleRepo, cache: cache, producer: producer}
}

// CreateRole creates a new role.
func (s *RoleService) CreateRole(ctx context.Context, req models.CreateRoleRequest) (*models.Role, error) {
	ctx, span := tracer.Start(ctx, "RoleService.CreateRole")
	defer span.End()
	span.SetAttributes(attribute.String("role.name", req.Name))

	now := time.Now().UTC()
	role := &models.Role{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, fmt.Errorf("create role: %w", err)
	}

	return role, nil
}

// GetRole retrieves a role by ID with caching.
func (s *RoleService) GetRole(ctx context.Context, roleID string) (*models.Role, error) {
	ctx, span := tracer.Start(ctx, "RoleService.GetRole")
	defer span.End()

	cacheKey := "role:" + roleID
	if cached, err := s.cache.Get(ctx, cacheKey); err == nil && cached != nil {
		var role models.Role
		if json.Unmarshal(cached, &role) == nil {
			return &role, nil
		}
	}

	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	if data, err := json.Marshal(role); err == nil {
		_ = s.cache.Set(ctx, cacheKey, data)
	}

	return role, nil
}

// ListRoles returns a paginated list.
func (s *RoleService) ListRoles(ctx context.Context, page, pageSize int) ([]models.Role, int64, error) {
	ctx, span := tracer.Start(ctx, "RoleService.ListRoles")
	defer span.End()

	return s.roleRepo.List(ctx, page, pageSize)
}

// UpdateRole modifies a role.
func (s *RoleService) UpdateRole(ctx context.Context, roleID string, req models.UpdateRoleRequest) (*models.Role, error) {
	ctx, span := tracer.Start(ctx, "RoleService.UpdateRole")
	defer span.End()

	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.Description != nil {
		role.Description = *req.Description
	}

	if err := s.roleRepo.Update(ctx, role); err != nil {
		return nil, err
	}

	_ = s.cache.Delete(ctx, "role:"+roleID)
	return role, nil
}

// DeleteRole removes a role.
func (s *RoleService) DeleteRole(ctx context.Context, roleID string) error {
	ctx, span := tracer.Start(ctx, "RoleService.DeleteRole")
	defer span.End()

	if err := s.roleRepo.Delete(ctx, roleID); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, "role:"+roleID)
	return nil
}

// AssignRoleToUser links a role to a user.
func (s *RoleService) AssignRoleToUser(ctx context.Context, userID, roleID string) error {
	ctx, span := tracer.Start(ctx, "RoleService.AssignRoleToUser")
	defer span.End()

	return s.roleRepo.AssignRoleToUser(ctx, userID, roleID)
}

// RemoveRoleFromUser unlinks a role from a user.
func (s *RoleService) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	ctx, span := tracer.Start(ctx, "RoleService.RemoveRoleFromUser")
	defer span.End()

	return s.roleRepo.RemoveRoleFromUser(ctx, userID, roleID)
}

// GetRolesForUser returns roles assigned to a user.
func (s *RoleService) GetRolesForUser(ctx context.Context, userID string) ([]models.Role, error) {
	ctx, span := tracer.Start(ctx, "RoleService.GetRolesForUser")
	defer span.End()

	return s.roleRepo.GetRolesForUser(ctx, userID)
}
