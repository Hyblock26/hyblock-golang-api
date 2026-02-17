package logger

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

const pingPath = "/professional-api/v2/ping"

// RequestLogger returns a chi middleware that logs each request (method, path, query, status, duration, request ID).
// Ping (health check) requests are not logged.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		reqID := middleware.GetReqID(r.Context())
		next.ServeHTTP(ww, r)
		if r.URL.Path == pingPath {
			return
		}
		dur := time.Since(start)
		args := []any{
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"duration_ms", dur.Milliseconds(),
		}
		if r.URL.RawQuery != "" {
			args = append(args, "query", r.URL.RawQuery)
		}
		if reqID != "" {
			args = append(args, "request_id", reqID)
		}
		L.Info("request", args...)
	})
}
