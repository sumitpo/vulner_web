package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"

	"hospital/internal/models"
)

func (s *Server) RequireSeed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := strings.TrimSpace(os.Getenv("HOSPITAL_SEED_KEY"))
		if key == "" {
			writeJSON(w, http.StatusForbidden, errJSON{Error: "seed disabled (HOSPITAL_SEED_KEY not set)"})
			return
		}
		if r.Header.Get("X-Seed-Key") != key {
			writeJSON(w, http.StatusUnauthorized, errJSON{Error: "invalid X-Seed-Key"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func decodeSeedJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: "invalid JSON"})
		return false
	}
	return true
}

func (s *Server) SeedDepartment(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct{ Name string }
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	name := strings.TrimSpace(b.Name)
	if name == "" {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: "name is required"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": s.store.AddDepartment(name)})
}

func (s *Server) SeedUser(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		Role        string `json:"role"`
		DisplayName string `json:"display_name"`
	}
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	u, err := s.store.CreateUser(strings.TrimSpace(b.Username), b.Password,
		models.Role(strings.TrimSpace(b.Role)), strings.TrimSpace(b.DisplayName))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": u.ID})
}

func (s *Server) SeedDoctor(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct {
		UserID       string `json:"user_id"`
		DepartmentID string `json:"department_id"`
		Specialty    string `json:"specialty"`
	}
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	id, err := s.store.AddDoctor(strings.TrimSpace(b.UserID), strings.TrimSpace(b.DepartmentID), strings.TrimSpace(b.Specialty))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) SeedNurse(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct {
		UserID       string `json:"user_id"`
		DepartmentID string `json:"department_id"`
	}
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	id, err := s.store.AddNurse(strings.TrimSpace(b.UserID), strings.TrimSpace(b.DepartmentID))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) SeedPatientProfile(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct {
		UserID   string `json:"user_id"`
		Phone    string `json:"phone"`
		RecordNo string `json:"record_no"`
	}
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	id, err := s.store.AddPatientProfile(strings.TrimSpace(b.UserID), strings.TrimSpace(b.Phone), strings.TrimSpace(b.RecordNo))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id})
}

func (s *Server) SeedAppointment(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct {
		PatientID string `json:"patient_id"`
		DoctorID  string `json:"doctor_id"`
		Scheduled string `json:"scheduled"`
		Note      string `json:"note"`
	}
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	at, err := time.Parse(time.RFC3339, strings.TrimSpace(b.Scheduled))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: "scheduled must be RFC3339"})
		return
	}
	if err := s.store.AddAppointment(strings.TrimSpace(b.PatientID), strings.TrimSpace(b.DoctorID), at, strings.TrimSpace(b.Note)); err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"status": "created"})
}

func (s *Server) SeedVisit(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	var b struct {
		PatientID      string `json:"patient_id"`
		DoctorID       string `json:"doctor_id"`
		DepartmentID   string `json:"department_id"`
		ChiefComplaint string `json:"chief_complaint"`
	}
	if !decodeSeedJSON(w, r, &b) {
		return
	}
	v, err := s.store.CreateVisit(strings.TrimSpace(b.PatientID), strings.TrimSpace(b.DoctorID),
		strings.TrimSpace(b.DepartmentID), strings.TrimSpace(b.ChiefComplaint))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errJSON{Error: err.Error()})
		return
	}
	if _, err := s.store.CreateBill(v.ID, v.PatientID, "Simulated imaging fee (seed)", int64(12_800)); err != nil {
		writeJSON(w, http.StatusInternalServerError, errJSON{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"visit_id": v.ID})
}

func (s *Server) SeedReset(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	s.store.Reset()
	writeJSON(w, http.StatusOK, map[string]string{"status": "reset"})
}
