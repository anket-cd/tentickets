package middleware

import (
	"context"
	"net/http"
	"strings"

	"tentickets-backend/models"
	"tentickets-backend/utils"
)

type contextKey string

const UserContextKey contextKey = "user"

type AuthUser struct {
	ID       int
	Username string
	Role     string
	FullName string
}

// CORS wraps the entire handler so OPTIONS preflight works on every path.
func CORS(allowedOrigin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := pickOrigin(r.Header.Get("Origin"), allowedOrigin)

			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Max-Age", "86400")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func pickOrigin(requestOrigin, configured string) string {
	if configured == "*" {
		if requestOrigin != "" {
			return requestOrigin
		}
		return "*"
	}
	if requestOrigin != "" && (configured == "" || originAllowed(requestOrigin, configured)) {
		return requestOrigin
	}
	if configured != "" {
		return configured
	}
	return "*"
}

func originAllowed(origin, configured string) bool {
	if origin == configured {
		return true
	}
	// Allow both localhost and 127.0.0.1 on any port in dev
	if strings.Contains(configured, "localhost") && strings.Contains(origin, "127.0.0.1") {
		return strings.HasSuffix(origin, strings.Split(configured, "localhost")[1])
	}
	if strings.Contains(configured, "127.0.0.1") && strings.Contains(origin, "localhost") {
		return strings.HasSuffix(origin, strings.Split(configured, "127.0.0.1")[1])
	}
	return false
}

func Auth(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.WriteError(w, http.StatusUnauthorized, "missing authorization header")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
				utils.WriteError(w, http.StatusUnauthorized, "invalid authorization header format")
				return
			}

			claims, err := utils.ParseToken(parts[1], jwtSecret)
			if err != nil {
				utils.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), UserContextKey, AuthUser{
				ID:       claims.UserID,
				Username: claims.Username,
				Role:     claims.Role,
				FullName: claims.FullName,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireAdmin(next http.Handler) http.Handler {
	return RequireRole(models.RoleAdmin)(next)
}

func RequireCashier(next http.Handler) http.Handler {
	return RequireRole(models.RoleCashier)(next)
}

func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user, ok := r.Context().Value(UserContextKey).(AuthUser)
			if !ok {
				utils.WriteError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if _, ok := allowed[user.Role]; !ok {
				utils.WriteError(w, http.StatusForbidden, "you do not have permission for this action")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func GetAuthUser(r *http.Request) (AuthUser, bool) {
	user, ok := r.Context().Value(UserContextKey).(AuthUser)
	return user, ok
}
