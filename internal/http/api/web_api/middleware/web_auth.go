// Package middleware holds the web API's middleware
package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/HugeSpaceship/HugeSpaceship/internal/db"
)

type ctxKey struct{}

// User returns who a request's API token belongs to, once WebAuthMiddleware has let it through
func User(r *http.Request) (db.TokenUser, bool) {
	user, ok := r.Context().Value(ctxKey{}).(db.TokenUser)
	return user, ok
}

// WriteError answers with an HTTP status and a JSON error, {"success":false,"error":"…"}
func WriteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"success": false, "error": message})
}

// WebAuthMiddleware lets through only requests with an API token, "Authorization: Bearer <token>",
// whose player has one of the roles. A missing or unknown token gets 401, and another role 403. It
// needs the database middleware before it.
func WebAuthMiddleware(roles ...string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !ok || strings.TrimSpace(token) == "" {
				w.Header().Set("WWW-Authenticate", "Bearer")
				WriteError(w, http.StatusUnauthorized, "An API token is required")
				return
			}
			conn, err := db.GetRequestConnection(r)
			if err != nil {
				panic(err)
			}
			user, err := db.UserByToken(conn, strings.TrimSpace(token))
			if errors.Is(err, db.ErrNoToken) {
				w.Header().Set("WWW-Authenticate", "Bearer")
				WriteError(w, http.StatusUnauthorized, "Invalid API token")
				return
			} else if err != nil {
				slog.Error("Failed to check API token", slog.Any("error", err))
				WriteError(w, http.StatusInternalServerError, "Failed to check API token")
				return
			}
			allowed := false
			for _, role := range roles {
				allowed = allowed || user.Role == role
			}
			if !allowed {
				slog.Warn("Player used the web API without the role for it", slog.String("user", user.Username),
					slog.String("role", user.Role), slog.String("path", r.URL.Path))
				WriteError(w, http.StatusForbidden, "You don't have permission to do this")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, user)))
		})
	}
}
