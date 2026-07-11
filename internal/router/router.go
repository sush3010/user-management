package router

import (
	"net/http"

	"github.com/gorilla/mux"

	"user-management/internal/auth"
	"user-management/internal/handler"
	"user-management/internal/middleware"
	"user-management/internal/repository"
)

// NewRouter wires up all routes with middleware.
func NewRouter(
	userHandler *handler.UserHandler,
	roleHandler *handler.RoleHandler,
	policyHandler *handler.SecurityPolicyHandler,
	healthHandler *handler.HealthHandler,
	jwtSvc *auth.JWTService,
	idempotencyRepo *repository.IdempotencyRepository,
) *mux.Router {
	r := mux.NewRouter()

	// Global middleware chain.
	r.Use(middleware.CORSMiddleware)
	r.Use(middleware.ContentTypeJSON)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.PaginationMiddleware)

	// Health endpoints (no auth required).
	r.HandleFunc("/health", healthHandler.Health).Methods("GET")
	r.HandleFunc("/ready", healthHandler.Ready).Methods("GET")

	// Auth endpoints (no auth required).
	authRouter := r.PathPrefix("/api/v1/auth").Subrouter()
	authRouter.HandleFunc("/login", userHandler.Login).Methods("POST")
	authRouter.HandleFunc("/refresh", userHandler.RefreshToken).Methods("POST")

	// Protected API routes.
	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(middleware.AuthMiddleware(jwtSvc))

	// Idempotency for create/delete.
	idempotent := middleware.IdempotencyMiddleware(idempotencyRepo)

	// --- User routes ---
	api.Handle("/users", idempotent(wrapFunc(userHandler.CreateUser))).Methods("POST")
	api.HandleFunc("/users", userHandler.ListUsers).Methods("GET")
	api.HandleFunc("/users/me", userHandler.GetCurrentUser).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.GetUser).Methods("GET")
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT")
	api.Handle("/users/{id}", idempotent(wrapFunc(userHandler.DeleteUser))).Methods("DELETE")
	api.HandleFunc("/users/{id}/change-password", userHandler.ChangePassword).Methods("POST")

	// --- Role routes ---
	api.Handle("/roles", idempotent(wrapFunc(roleHandler.CreateRole))).Methods("POST")
	api.HandleFunc("/roles", roleHandler.ListRoles).Methods("GET")
	api.HandleFunc("/roles/{id}", roleHandler.GetRole).Methods("GET")
	api.HandleFunc("/roles/{id}", roleHandler.UpdateRole).Methods("PUT")
	api.Handle("/roles/{id}", idempotent(wrapFunc(roleHandler.DeleteRole))).Methods("DELETE")

	// --- User-Role routes ---
	api.HandleFunc("/users/{id}/roles", roleHandler.GetUserRoles).Methods("GET")
	api.HandleFunc("/users/{id}/roles", roleHandler.AssignRole).Methods("POST")
	api.HandleFunc("/users/{id}/roles/{roleId}", roleHandler.RemoveRole).Methods("DELETE")

	// --- Security policy routes ---
	api.Handle("/security-policies", idempotent(wrapFunc(policyHandler.CreatePolicy))).Methods("POST")
	api.HandleFunc("/security-policies", policyHandler.ListPolicies).Methods("GET")
	api.HandleFunc("/security-policies/{id}", policyHandler.GetPolicy).Methods("GET")
	api.HandleFunc("/security-policies/{id}", policyHandler.UpdatePolicy).Methods("PUT")
	api.Handle("/security-policies/{id}", idempotent(wrapFunc(policyHandler.DeletePolicy))).Methods("DELETE")

	// --- User-Security policy routes ---
	api.HandleFunc("/users/{id}/security-policies", policyHandler.GetUserPolicies).Methods("GET")
	api.HandleFunc("/users/{id}/security-policies", policyHandler.LinkPolicy).Methods("POST")
	api.HandleFunc("/users/{id}/security-policies/{policyId}", policyHandler.UnlinkPolicy).Methods("DELETE")

	return r
}

// wrapFunc wraps an http.HandlerFunc into an http.Handler.
func wrapFunc(fn func(w http.ResponseWriter, r *http.Request)) http.Handler {
	return http.HandlerFunc(fn)
}
