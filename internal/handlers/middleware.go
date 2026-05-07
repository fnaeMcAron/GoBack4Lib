package handlers

import (
	"context"
	"net/http"
	"strings"

	"library-app/internal/auth"
)

type contextKey string

const (
	RoleKey   contextKey = "userRole"
	UserIDKey contextKey = "userId"
)

func (h *Handler) AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "приложите ваш токен к запросу пожалуйста", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "правильно будет Bearer", http.StatusUnauthorized)
			return
		}

		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			http.Error(w, "невалидный токен", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), RoleKey, claims.Role)
		ctx = context.WithValue(ctx, UserIDKey, claims.UserID)

		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

func (h *Handler) AdminOnly(next http.HandlerFunc) http.HandlerFunc {
	return h.AuthMiddleware(func(w http.ResponseWriter, r *http.Request) {
		role := r.Context().Value(RoleKey).(string)
		if role != "admin" {
			http.Error(w, "доступ запрещен, это только для библиотекарей", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
