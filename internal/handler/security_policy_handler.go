package handler

import (
	"net/http"

	"github.com/gorilla/mux"

	"user-management/internal/middleware"
	"user-management/internal/models"
	"user-management/internal/service"
)

// SecurityPolicyHandler handles HTTP requests for security policy operations.
type SecurityPolicyHandler struct {
	policySvc *service.SecurityPolicyService
}

// NewSecurityPolicyHandler creates a new SecurityPolicyHandler.
func NewSecurityPolicyHandler(policySvc *service.SecurityPolicyService) *SecurityPolicyHandler {
	return &SecurityPolicyHandler{policySvc: policySvc}
}

// CreatePolicy handles POST /api/v1/security-policies
func (h *SecurityPolicyHandler) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req models.CreateSecurityPolicyRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Name == "" {
		respondError(w, http.StatusBadRequest, "name is required")
		return
	}

	policy, err := h.policySvc.CreatePolicy(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(w, http.StatusCreated, policy)
}

// GetPolicy handles GET /api/v1/security-policies/{id}
func (h *SecurityPolicyHandler) GetPolicy(w http.ResponseWriter, r *http.Request) {
	policyID := mux.Vars(r)["id"]

	policy, err := h.policySvc.GetPolicy(r.Context(), policyID)
	if err != nil {
		respondError(w, http.StatusNotFound, "policy not found")
		return
	}

	respondSuccess(w, http.StatusOK, policy)
}

// ListPolicies handles GET /api/v1/security-policies
func (h *SecurityPolicyHandler) ListPolicies(w http.ResponseWriter, r *http.Request) {
	pagination := middleware.GetPaginationFromContext(r.Context())

	policies, total, err := h.policySvc.ListPolicies(r.Context(), pagination.Page, pagination.PageSize)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list policies")
		return
	}

	respondPaginated(w, policies, pagination.Page, pagination.PageSize, total)
}

// UpdatePolicy handles PUT /api/v1/security-policies/{id}
func (h *SecurityPolicyHandler) UpdatePolicy(w http.ResponseWriter, r *http.Request) {
	policyID := mux.Vars(r)["id"]

	var req models.UpdateSecurityPolicyRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	policy, err := h.policySvc.UpdatePolicy(r.Context(), policyID, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, policy)
}

// DeletePolicy handles DELETE /api/v1/security-policies/{id}
func (h *SecurityPolicyHandler) DeletePolicy(w http.ResponseWriter, r *http.Request) {
	policyID := mux.Vars(r)["id"]

	if err := h.policySvc.DeletePolicy(r.Context(), policyID); err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusNoContent, nil)
}

// LinkPolicy handles POST /api/v1/users/{id}/security-policies
func (h *SecurityPolicyHandler) LinkPolicy(w http.ResponseWriter, r *http.Request) {
	userID := mux.Vars(r)["id"]

	var req models.LinkPolicyRequest
	if err := decodeJSON(r, &req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.policySvc.LinkPolicyToUser(r.Context(), userID, req.SecurityPolicyID); err != nil {
		respondError(w, http.StatusConflict, err.Error())
		return
	}

	respondSuccess(w, http.StatusCreated, map[string]string{"message": "policy linked"})
}

// UnlinkPolicy handles DELETE /api/v1/users/{id}/security-policies/{policyId}
func (h *SecurityPolicyHandler) UnlinkPolicy(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userID := vars["id"]
	policyID := vars["policyId"]

	if err := h.policySvc.UnlinkPolicyFromUser(r.Context(), userID, policyID); err != nil {
		respondError(w, http.StatusNotFound, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, map[string]string{"message": "policy unlinked"})
}

// GetUserPolicies handles GET /api/v1/users/{id}/security-policies
func (h *SecurityPolicyHandler) GetUserPolicies(w http.ResponseWriter, r *http.Request) {
	userID := mux.Vars(r)["id"]

	policies, err := h.policySvc.GetPoliciesForUser(r.Context(), userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	respondSuccess(w, http.StatusOK, policies)
}
