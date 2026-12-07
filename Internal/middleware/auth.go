package middleware

import (
	"context"
	"net/http"
	"strings"

	"server/Internal/auth"
)

type tokenValidator interface {
	ValidateToken(tokenString string) (*auth.Claims, error)
}

func Auth(service tokenValidator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			scheme, tokenString, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(tokenString) == "" {
				http.Error(w, "Bearer token is required", http.StatusUnauthorized)
				return
			}

			claims, err := service.ValidateToken(strings.TrimSpace(tokenString))
			if err != nil {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := auth.WithClaims(r.Context(), claims)
			// Existing invoice handler reads this exact context key.
			ctx = context.WithValue(ctx, "userId", claims.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
