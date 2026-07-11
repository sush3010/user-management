package handler

import (
	"encoding/json"
	"net/http"

	"user-management/internal/models"
)

// respondJSON writes a JSON response.
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

// respondError writes a JSON error response.
func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, models.APIResponse{
		Success: false,
		Error:   msg,
	})
}

// respondSuccess writes a JSON success response.
func respondSuccess(w http.ResponseWriter, status int, data interface{}) {
	respondJSON(w, status, models.APIResponse{
		Success: true,
		Data:    data,
	})
}

// respondPaginated writes a paginated JSON response.
func respondPaginated(w http.ResponseWriter, data interface{}, page, pageSize int, totalCount int64) {
	totalPages := int(totalCount) / pageSize
	if int(totalCount)%pageSize != 0 {
		totalPages++
	}
	respondJSON(w, http.StatusOK, models.PaginatedResponse{
		Data:       data,
		Page:       page,
		PageSize:   pageSize,
		TotalCount: totalCount,
		TotalPages: totalPages,
	})
}

// decodeJSON reads and decodes a JSON request body.
func decodeJSON(r *http.Request, dst interface{}) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}
