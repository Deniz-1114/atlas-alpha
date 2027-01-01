package middleware

import (
	"context"
	"net/http"
	"strings"
)

// AuthConfig holds authentication configuration.
type AuthConfig struct {
	Enabled       bool
	AdminToken    string
	AllowedIPs    []string
	RequireAuth   bool
}

// AuthMiddleware provides authentication and authorization.
func AuthMiddleware(config AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !config.Enabled {
				next.ServeHTTP(w, r)
				return
			}

			// Check IP allowlist
			if len(config.AllowedIPs) > 0 {
				clientIP := getClientIP(r)
				allowed := false
				for _, ip := range config.AllowedIPs {
					if ip == clientIP || ip == "0.0.0.0/0" {
						allowed = true
						break
					}
				}
				if !allowed {
					http.Error(w, "IP not allowed", http.StatusForbidden)
					return
				}
			}

			// Check admin token for protected routes
			if config.RequireAuth && config.AdminToken != "" {
				authHeader := r.Header.Get("Authorization")
				if authHeader == "" {
					http.Error(w, "missing authorization header", http.StatusUnauthorized)
					return
				}

				token := strings.TrimPrefix(authHeader, "Bearer ")
				if token == authHeader {
					http.Error(w, "invalid authorization format", http.StatusUnauthorized)
					return
				}

				if token != config.AdminToken {
					http.Error(w, "invalid token", http.StatusUnauthorized)
					return
				}
			}

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), "authenticated", true)))
		})
	}
}

func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}

// RequireAuth is a middleware that requires authentication for specific routes.
func RequireAuth(config AuthConfig) func(http.Handler) http.Handler {
	cfg := config
	cfg.RequireAuth = true
	return AuthMiddleware(cfg)
}