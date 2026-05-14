package handlers

import (
	"context"
	"net/http"

	"hospital/internal/models"
)

type ctxKey int

const keyUser ctxKey = 1

// RequireAuth parses the session cookie and attaches User to the request context.
func (s *Server) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := sessionToken(r)
		if tok == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		u, ok := s.store.SessionUser(tok)
		if !ok || u == nil {
			clearSessionCookie(w)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), keyUser, u)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole enforces role; must run after RequireAuth.
func (s *Server) RequireRole(roles ...models.Role) func(http.Handler) http.Handler {
	roleSet := make(map[models.Role]struct{}, len(roles))
	for _, rl := range roles {
		roleSet[rl] = struct{}{}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, ok := r.Context().Value(keyUser).(*models.User)
			if !ok || u == nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			if _, ok := roleSet[u.Role]; !ok {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func userFrom(r *http.Request) *models.User {
	u, _ := r.Context().Value(keyUser).(*models.User)
	return u
}
