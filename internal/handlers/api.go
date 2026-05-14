package handlers

import (
	"encoding/json"
	"net/http"
)

type errJSON struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// APIHealth is a liveness probe.
func (s *Server) APIHealth(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// APIDepartments is public JSON for dropdowns and booking.
func (s *Server) APIDepartments(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, s.store.ListDepartments())
}

type publicDoctorRow struct {
	ID           string `json:"id"`
	UserID       string `json:"user_id"`
	DepartmentID string `json:"department_id"`
	Specialty    string `json:"specialty"`
	DisplayName  string `json:"display_name"`
}

// APIDoctorsPublic lists doctors (demo-only).
func (s *Server) APIDoctorsPublic(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, s.publicDoctorRows())
}

func (s *Server) publicDoctorRows() []publicDoctorRow {
	var out []publicDoctorRow
	for _, d := range s.store.ListDoctors() {
		out = append(out, publicDoctorRow{
			ID: d.ID, UserID: d.UserID, DepartmentID: d.DepartmentID,
			Specialty: d.Specialty, DisplayName: s.store.DisplayNameForUser(d.UserID),
		})
	}
	return out
}

type publicNurseRow struct {
	ID           string `json:"id"`
	UserID       string `json:"user_id"`
	DepartmentID string `json:"department_id"`
	DisplayName  string `json:"display_name"`
}

// APINursesPublic lists nurses for guests (demo directory).
func (s *Server) APINursesPublic(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	writeJSON(w, http.StatusOK, s.publicNurseRows())
}

func (s *Server) publicNurseRows() []publicNurseRow {
	var out []publicNurseRow
	for _, n := range s.store.ListNurses() {
		out = append(out, publicNurseRow{
			ID: n.ID, UserID: n.UserID, DepartmentID: n.DepartmentID,
			DisplayName: s.store.DisplayNameForUser(n.UserID),
		})
	}
	return out
}
