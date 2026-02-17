package pipeline

import (
	"context"
	"net/http"

	"bitbucket.org/hyblock/go-api/pkg/response"
)

type contextKey string

const requestKey contextKey = "request"

// RequestMiddleware instantiates the request with reqFactory, runs ProcessRequest,
// stores the request in context on success, and returns HTTP 4xx on failure.
// Use Request(ctx) in the handler to retrieve the processed request.
func RequestMiddleware(reqFactory func() interface{}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			req := reqFactory()
			if req == nil {
				response.WriteError(w, http.StatusBadRequest, "INVALID_INPUT", "request factory returned nil")
				return
			}
			if err := ProcessRequest(r, req); err != nil {
				status := http.StatusBadRequest
				message := err.Error()
				if pe, ok := err.(*PipelineError); ok {
					status = pe.Status
					message = pe.Message
				}
				response.WriteError(w, status, "INVALID_INPUT", message)
				return
			}
			ctx := context.WithValue(r.Context(), requestKey, req)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Request returns the request stored in context by RequestMiddleware, or nil.
func Request(ctx context.Context) interface{} {
	return ctx.Value(requestKey)
}
