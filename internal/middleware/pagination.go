package middleware

import (
	"context"
	"net/http"
	"strconv"

	"user-management/internal/models"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

type paginationKey string

const paginationCtxKey paginationKey = "pagination"

// PaginationMiddleware extracts page and page_size query params.
func PaginationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page := defaultPage
		pageSize := defaultPageSize

		if v := r.URL.Query().Get("page"); v != "" {
			if p, err := strconv.Atoi(v); err == nil && p > 0 {
				page = p
			}
		}

		if v := r.URL.Query().Get("page_size"); v != "" {
			if ps, err := strconv.Atoi(v); err == nil && ps > 0 {
				pageSize = ps
			}
		}

		if pageSize > maxPageSize {
			pageSize = maxPageSize
		}

		params := models.PaginationParams{Page: page, PageSize: pageSize}
		ctx := context.WithValue(r.Context(), paginationCtxKey, params)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetPaginationFromContext retrieves pagination parameters from context.
func GetPaginationFromContext(ctx context.Context) models.PaginationParams {
	if p, ok := ctx.Value(paginationCtxKey).(models.PaginationParams); ok {
		return p
	}
	return models.PaginationParams{Page: defaultPage, PageSize: defaultPageSize}
}
