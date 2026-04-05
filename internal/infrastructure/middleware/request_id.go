package middleware

import (
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/wurlinney/test-backend-wurlinney/internal/infrastructure/logger"
)

const RequestIDHeader = "X-Request-ID"

// RequestID генерирует уникальный request_id для каждого запроса.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get(RequestIDHeader)
		if _, err := uuid.Parse(reqID); err != nil {
			reqID = uuid.New().String()
		}

		ctx := WithRequestID(r.Context(), reqID)
		ctx = logger.WithAttrs(ctx, slog.String("request_id", reqID))

		w.Header().Set(RequestIDHeader, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
