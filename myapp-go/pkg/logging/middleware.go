package logging

import (
	"log/slog"
	"net/http"

	"github.com/actforgood/xconf"
	"github.com/actforgood/xtransport"
	httpTransportMiddleware "github.com/actforgood/xtransport/http/middleware"
)

// LoggerWithCorrelationIDMiddleware is a decorator/middleware that enriches the request' logger with request's correlation id.
func LoggerWithCorrelationIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		correlationID := xtransport.CorrelationIDFromContext(r.Context())
		newR := r
		if correlationID != "" {
			logger := LoggerFromContext(r.Context()).With("correlationId", correlationID)
			ctx := ContextWithLogger(r.Context(), logger)
			newR = r.WithContext(ctx)
		}

		next.ServeHTTP(w, newR)
	})
}

// ContextWithLoggerMiddleware is a decorator/middleware that sets the logger on request context.
func ContextWithLoggerMiddleware(next http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		newCtx := ContextWithLogger(r.Context(), logger)
		newR := r.WithContext(newCtx)

		next.ServeHTTP(w, newR)
	})
}

// AccessLogCallback returns a [httpTransportMiddleware.AccessRequestCallbeck]
// that skips logging for /health endpoint requests.
func AccessLogCallback(cfg xconf.Config) httpTransportMiddleware.AccessRequestCallbeck {
	return func(r *http.Request) bool {
		if r.URL.Path == "/health" {
			return false // skip logging for health check requests
		}

		return true
	}
}
