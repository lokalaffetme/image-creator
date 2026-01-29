package middleware

import (
	"internal-image-generator/internal/logging"
	"net/http"
)

func ValidateTokenMiddleWare(allowedTokens []string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			const authHeader = "X-Token"
			token := r.Header.Get(authHeader)
			if token == "" {
				logging.ApplicationLogger.Warnw(
					"Missing auth token",
					"path", r.URL.Path,
					"method", r.Method,
					"remote_addr", r.RemoteAddr,
				)
				http.Error(w, "Missing token", http.StatusUnauthorized)
				return
			}

			valid := false
			for _, value := range allowedTokens {
				if value == token {
					valid = true
					break
				}
			}
			if !valid {
				logging.ApplicationLogger.Warnw(
					"Invalid auth token",
					"path", r.URL.Path,
					"method", r.Method,
					"remote_addr", r.RemoteAddr,
					"token", token,
				)
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
