package middleware

import (
	"cinema-booking/internal/auth"
	"cinema-booking/internal/domain"
	"cinema-booking/internal/handler"
	"context"
	"net/http"
	"strings"
)

type ctxKey string

var (
	CtxUserID   ctxKey = "user_id"
	CtxUserRole ctxKey = "user_role"
)

type AuthMiddleware struct {
	jwtManager *auth.JWTManager
}

func NewAuthMiddleware(jwtManager *auth.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{jwtManager: jwtManager}
}

func (m *AuthMiddleware) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			handler.WriteHTTPError(w, http.StatusUnauthorized, "token missing")
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := m.jwtManager.ParseJWTToken(tokenString)
		if err != nil {
			handler.WriteHTTPError(w, http.StatusUnauthorized, "invalid token")
			return
		}

		ctx := context.WithValue(r.Context(), CtxUserID, claims.UserID)
		ctx = context.WithValue(ctx, CtxUserRole, claims.UserRole)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := r.Context().Value(CtxUserRole).(domain.UserRole)
		if !ok || role != domain.RoleAdmin {
			handler.WriteHTTPError(w, http.StatusForbidden, "forbidden")
			return
		}
		next.ServeHTTP(w, r)
	})
}
