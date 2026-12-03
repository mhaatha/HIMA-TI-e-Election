package middleware

import (
	"log/slog"
	"net/http"
)

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			slog.With("method", r.Method, "path", r.URL.Path).Info("request received from client")
			next.ServeHTTP(w, r)
		},
	)
}
