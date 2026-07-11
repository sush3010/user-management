package middleware

import (
	"bytes"
	"io"
	"net/http"

	"user-management/internal/repository"
)

// IdempotencyMiddleware checks the Idempotency-Key header for create/delete deduplication.
func IdempotencyMiddleware(repo *repository.IdempotencyRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			ctx := r.Context()
			ctx, span := tracer.Start(ctx, "middleware.Idempotency")
			defer span.End()

			// Check if key was already processed.
			statusCode, body, found, err := repo.Lookup(ctx, key)
			if err != nil {
				http.Error(w, `{"error":"idempotency check failed"}`, http.StatusInternalServerError)
				return
			}
			if found {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Idempotent-Replayed", "true")
				w.WriteHeader(statusCode)
				_, _ = w.Write(body)
				return
			}

			// Capture response for storage.
			recorder := &responseRecorder{
				ResponseWriter: w,
				body:           &bytes.Buffer{},
				statusCode:     http.StatusOK,
			}
			next.ServeHTTP(recorder, r.WithContext(ctx))

			// Store result only for successful or client-error responses.
			if recorder.statusCode < 500 {
				_ = repo.Store(ctx, key, recorder.statusCode, recorder.body.Bytes())
			}
		})
	}
}

type responseRecorder struct {
	http.ResponseWriter
	body       *bytes.Buffer
	statusCode int
}

func (rr *responseRecorder) WriteHeader(code int) {
	rr.statusCode = code
	rr.ResponseWriter.WriteHeader(code)
}

func (rr *responseRecorder) Write(b []byte) (int, error) {
	rr.body.Write(b)
	return rr.ResponseWriter.Write(b)
}

// ReadBody is a helper to read and restore the request body.
func ReadBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1 MB limit
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}
