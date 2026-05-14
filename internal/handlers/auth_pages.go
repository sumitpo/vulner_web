package handlers

import (
	"net/http"
	"net/url"
	"strings"

	"hospital/internal/logging"
	"hospital/internal/models"
)

// Home renders the public landing page (guests see departments, doctors, nurses).
func (s *Server) Home(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	s.renderLayout(w, "home", s.publicHomeData())
}

// Login handles form-based login.
func (s *Server) Login(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.loginForm(w, r)
	case http.MethodPost:
		s.loginSubmit(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) loginForm(w http.ResponseWriter, r *http.Request) {
	s.renderLayout(w, "login", map[string]any{
		"Error": r.URL.Query().Get("err"),
	})
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	user := strings.TrimSpace(r.PostFormValue("username"))
	pass := r.PostFormValue("password")
	u, err := s.store.Authenticate(user, pass)
	if err != nil {
		q := url.QueryEscape(err.Error())
		http.Redirect(w, r, "/login?err="+q, http.StatusSeeOther)
		return
	}
	tok := s.store.CreateSession(u.ID)
	setSessionCookie(w, tok)
	logging.L.Info().Str("user", u.Username).Str("role", string(u.Role)).Msg("user logged in")
	http.Redirect(w, r, "/app", http.StatusSeeOther)
}

// Logout ends the session.
func (s *Server) Logout(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	if tok := sessionToken(r); tok != "" {
		s.store.Logout(tok)
	}
	clearSessionCookie(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// AppRoot redirects to the role-specific workspace.
func (s *Server) AppRoot(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	u := userFrom(r)
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	path, ok := workspacePathForRole(u.Role)
	if !ok {
		http.Error(w, "unknown role", http.StatusForbidden)
		return
	}
	http.Redirect(w, r, path, http.StatusSeeOther)
}

func workspacePathForRole(role models.Role) (string, bool) {
	switch role {
	case models.RoleAdmin:
		return "/app/admin", true
	case models.RoleDoctor:
		return "/app/doctor", true
	case models.RoleNurse:
		return "/app/nurse", true
	case models.RolePatient:
		return "/app/patient", true
	default:
		return "", false
	}
}
