package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/grupo-mariposa/service-b/internal/domain"
)

type contextKey string

const (
	contextUserID contextKey = "userID"
	contextRole   contextKey = "role"
)

func AuthMiddleware(authValidator domain.AuthValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := ExtractBearerToken(r.Header.Get("Authorization"))
			if token == "" {
				writeError(w, http.StatusUnauthorized, "Missing or invalid Authorization header")
				return
			}

			result, err := authValidator.ValidateToken(r.Context(), token)
			if err != nil || !result.Valid {
				writeError(w, http.StatusUnauthorized, "Invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), contextUserID, result.UserID)
			ctx = context.WithValue(ctx, contextRole, result.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func ExtractBearerToken(authHeader string) string {
	if authHeader == "" {
		return ""
	}
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(authHeader, "Bearer ")
}

func UserIDFromContext(ctx context.Context) (string, bool) {
	val := ctx.Value(contextUserID)
	if val == nil {
		return "", false
	}
	userID, ok := val.(string)
	return userID, ok
}

func RoleFromContext(ctx context.Context) (string, bool) {
	val := ctx.Value(contextRole)
	if val == nil {
		return "", false
	}
	role, ok := val.(string)
	return role, ok
}
