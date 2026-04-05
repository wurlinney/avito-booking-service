package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

// responseWriter оборачивает http.ResponseWriter для захвата статус-кода.
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Logger логирует HTTP-запросы с уровнем, зависящим от статуса ответа.
func Logger(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(rw, r)

			attrs := []any{
				"method", r.Method,
				"path", r.URL.Path,
				"status", rw.statusCode,
				"duration_ms", time.Since(start).Milliseconds(),
			}

			ctx := r.Context()
			switch {
			case rw.statusCode >= 500:
				log.ErrorContext(ctx, "http request", attrs...)
			case rw.statusCode >= 400:
				log.WarnContext(ctx, "http request", attrs...)
			default:
				log.InfoContext(ctx, "http request", attrs...)
			}
		})
	}
}
