package middleware

import (
	"context"
	"net/http"
	"strings"

	"hwproject/internal/server/auth"
)

type JWTSigner interface {
	ParseToken(tokenString string) (*auth.Claims, error)
}

func AuthMiddleware(jwtSigner JWTSigner) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// Пытаемся получить токен из Cookie
			var tokenString string
			if cookie, err := r.Cookie("auth_token"); err == nil {
				tokenString = cookie.Value
			} else {
				// Если нет в cookie, проверяем Authorization header
				authHeader := r.Header.Get("Authorization")
				if authHeader == "" {
					http.Error(w, "Authorization required", http.StatusUnauthorized)
					return
				}

				parts := strings.Split(authHeader, " ")
				if len(parts) != 2 || parts[0] != "Bearer" {
					http.Error(w, "Invalid Authorization header", http.StatusUnauthorized)
					return
				}
				tokenString = parts[1]
			}

			// Парсим токен
			claims, err := jwtSigner.ParseToken(tokenString)
			if err != nil {
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), "userUID", claims.UserUID)
			next.ServeHTTP(w, r.WithContext(ctx))
		}
	}
}
