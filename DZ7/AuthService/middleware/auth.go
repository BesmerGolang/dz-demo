package middleware

import (
	"context"
	"dz7/pkg/jwt"
	"net/http"
	"strings"
)

type ctxKey string

const PhoneKey ctxKey = "phone"

func AuthMiddleware(jwtManager *jwt.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, "Missing or invalid token", http.StatusUnauthorized)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			phone, err := jwtManager.Parse(tokenString)
			if err != nil {
				http.Error(w, "Invalid token", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), PhoneKey, phone)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
