package handler

import (
	"net/http"

	"github.com/gorilla/mux"

	"user-management/internal/middleware"
	"user-management/internal/models"
	"user-management/internal/service"
)

// RoleHandler handles HTTP requests for role operations.
type RoleHandler struct {
	roleSvc *service.RoleService
}

// NewRoleHandler creates a new RoleHandler.
func NewRoleHandler(roleSvc *service.RoleService) *RoleHandler {
	return &RoleHandler{roleSvc: roleSvc}
}

// CreateRole handles POST /api/v1/roles
func (h *RoleHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req models.CreateRoleRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	role, err := h.roleSvc.CreateRole(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(w, http.StatusCreated, role)
}

// GetRole handles GET /api/v1/roles/{id}
func (h *RoleHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	roleID := mux.Vars(r)["id"]

	role, err := h.roleSvc.GetRole(r.Context(), roleID)
	if err != nil {
		respondError(w, http.StatusNotFound, "role not found")
		return
	}

	respondSuccess(w, http.StatusOK, role)
}

// ListRoles handles GET /api/v1/roles
func (h *RoleHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	pagination := middleware.GetPaginationFromContext(r.Context())

	roles, total, err := h.roleSvc.ListRoles(r.Context(), pagination.Page, pagination.PageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list roles")
		return
	}

	respondPaginated(w, roles, pagination.Page, pagination.PageSize, total)
}

// UpdateRole handles PUT /api/v1/roles/{id}
func (h *RoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	roleID := mux.Vars(r)["id"]

	var req models.UpdateRoleRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	role, err := h.roleSvc.UpdateRole(r.Context(), roleID, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, role)
}

// DeleteRole handles DELETE /api/v1/roles/{id}
func (h *RoleHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	roleID := mux.Vars(r)["id"]

	if err := h.roleSvc.DeleteRole(r.Context(), roleID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusNoContent, nil)
}

// AssignRole handles POST /api/v1/users/{id}/roles
func (h *RoleHandler) AssignRole(w http.ResponseWriter, r *http.Request) {
	userID := mux.Vars(r)["id"]

	var req models.AssignRoleRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.roleSvc.AssignRoleToUser(r.Context(), userID, req.RoleID); err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(w, http.StatusCreated, map[string]string{"message": "role assigned"})
}

// RemoveRole handles DELETE /api/v1/users/{id}/roles/{roleId}
func (h *RoleHandler) RemoveRole(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]
	roleID := vars["roleId"]

	if err := h.roleSvc.RemoveRoleFromUser(r.Context(), userID, roleID); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, map[string]string{"message": "role removed"})
}

// GetUserRoles handles GET /api/v1/users/{id}/roles
func (h *RoleHandler) GetUserRoles(w http.ResponseWriter, r *http.Request) {
	userID := mux.Vars(r)["id"]

	roles, err := h.roleSvc.GetRolesForUser(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, roles)
}
