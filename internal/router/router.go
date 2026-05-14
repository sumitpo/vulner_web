package router

import (
	"net/http"
	"runtime/debug"

	"github.com/go-chi/chi/v5"

	"hospital/internal/handlers"
	"hospital/internal/logging"
)

// New builds a chi router: public pages, cookie sessions (no JWT), role-scoped /app, seed API.
func New(h *handlers.Server) http.Handler {
	r := chi.NewRouter()
	applyMiddleware(r)
	registerPublicRoutes(r, h)
	registerReadAPIRoutes(r, h)
	registerSeedRoutes(r, h)
	registerAppRoutes(r, h)
	return r
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				logging.L.Error().Interface("panic", rec).Bytes("stack", debug.Stack()).Msg("panic in request handler (recovered)")
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
