// Package handlers serves pages and JSON APIs. Templates live in internal/ui/templates.
package handlers

import (
	"html/template"
	"net/http"
	"sync"

	"hospital/internal/store"
	"hospital/internal/ui"
)

const sessionCookie = "hospital_session"

// Server is the HTTP handler bundle.
type Server struct {
	store store.Store
	tmpl  map[string]*template.Template
	mu    sync.RWMutex
}

// New precompiles templates.
func New(st store.Store) *Server {
	s := &Server{store: st, tmpl: make(map[string]*template.Template)}
	s.tmpl["home"] = mustPair("templates/layout_public.html", "templates/home.html")
	s.tmpl["login"] = mustPair("templates/layout_public.html", "templates/login.html")
	s.tmpl["admin"] = mustPair("templates/app_shell.html", "templates/admin.html")
	s.tmpl["doctor"] = mustPair("templates/app_shell.html", "templates/doctor.html")
	s.tmpl["nurse"] = mustPair("templates/app_shell.html", "templates/nurse.html")
	s.tmpl["patient"] = mustPair("templates/app_shell.html", "templates/patient.html")
	return s
}

func mustPair(layout, page string) *template.Template {
	return template.Must(template.ParseFS(ui.Files, layout, page))
}

func (s *Server) renderLayout(w http.ResponseWriter, name string, data any) {
	s.mu.RLock()
	t := s.tmpl[name]
	s.mu.RUnlock()
	if t == nil {
		http.Error(w, "template not found", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	var err error
	if name == "home" || name == "login" {
		err = t.ExecuteTemplate(w, "layout", data)
	} else {
		err = t.ExecuteTemplate(w, "shell", data)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func sessionToken(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return ""
	}
	return c.Value
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
	})
}
