package middleware

import (
	"log/slog"
	"net/http"
)

var logger = slog.Default()

// log the request and move on
func LogRequestMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestId := GetRequestDetails(r.Context())
		logger.Info("request", "method", r.Method, "path", r.URL.Path, "request_id", requestId)

		next.ServeHTTP(w, r)
	})
}
