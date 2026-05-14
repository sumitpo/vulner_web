package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hospital/internal/logging"
	"hospital/internal/models"
)

var errAdminPickRole = errors.New("admin: choose doctor, nurse, or patient")

// --- admin ---

func (s *Server) AdminHome(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	u := userFrom(r)
	s.renderLayout(w, "admin", map[string]any{
		"User":         u,
		"Departments":  s.store.ListDepartments(),
		"Users":        s.store.AllUsers(),
		"Doctors":      s.store.ListDoctors(),
		"Nurses":       s.store.ListNurses(),
		"Patients":     s.store.ListPatients(),
		"Flash":        r.URL.Query().Get("ok"),
		"Error":        r.URL.Query().Get("err"),
	})
}

func (s *Server) AdminAddDepartment(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	_ = r.ParseForm()
	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		http.Redirect(w, r, "/app/admin?err=name+required", http.StatusSeeOther)
		return
	}
	s.store.AddDepartment(name)
	http.Redirect(w, r, "/app/admin?ok=1", http.StatusSeeOther)
}

func (s *Server) AdminAddStaff(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	_ = r.ParseForm()
	username := strings.TrimSpace(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	display := strings.TrimSpace(r.PostFormValue("display_name"))
	role := models.Role(strings.TrimSpace(r.PostFormValue("role")))
	if username == "" || password == "" {
		http.Redirect(w, r, "/app/admin?err=credentials", http.StatusSeeOther)
		return
	}
	usr, err := s.store.CreateUser(username, password, role, display)
	if err != nil {
		http.Redirect(w, r, "/app/admin?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	if err := s.attachNewStaffProfile(usr, role, r); err != nil {
		if errors.Is(err, errAdminPickRole) {
			http.Redirect(w, r, "/app/admin?err=choose+doctor+nurse+or+patient", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/app/admin?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	logging.L.Info().Str("new_user", username).Str("role", string(role)).Msg("admin created account")
	http.Redirect(w, r, "/app/admin?ok=1", http.StatusSeeOther)
}

func (s *Server) attachNewStaffProfile(usr *models.User, role models.Role, r *http.Request) error {
	switch role {
	case models.RoleDoctor:
		deptID := strings.TrimSpace(r.PostFormValue("department_id"))
		if deptID == "" {
			return errors.New("doctor requires department")
		}
		spec := strings.TrimSpace(r.PostFormValue("specialty"))
		_, err := s.store.AddDoctor(usr.ID, deptID, spec)
		return err
	case models.RoleNurse:
		deptID := strings.TrimSpace(r.PostFormValue("department_id"))
		if deptID == "" {
			return errors.New("nurse requires department")
		}
		_, err := s.store.AddNurse(usr.ID, deptID)
		return err
	case models.RolePatient:
		phone := strings.TrimSpace(r.PostFormValue("phone"))
		rec := strings.TrimSpace(r.PostFormValue("record_no"))
		_, err := s.store.AddPatientProfile(usr.ID, phone, rec)
		return err
	default:
		return errAdminPickRole
	}
}

// --- doctor ---

func (s *Server) DoctorHome(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	u := userFrom(r)
	doc, ok := s.store.DoctorByUserID(u.ID)
	if !ok {
		http.Error(w, "no doctor profile", http.StatusForbidden)
		return
	}
	s.renderLayout(w, "doctor", s.doctorHomeData(u, doc, r))
}

func (s *Server) DoctorCreateVisit(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	u := userFrom(r)
	doc, ok := s.store.DoctorByUserID(u.ID)
	if !ok {
		http.Error(w, "no doctor profile", http.StatusForbidden)
		return
	}
	_ = r.ParseForm()
	pid := strings.TrimSpace(r.PostFormValue("patient_id"))
	complaint := strings.TrimSpace(r.PostFormValue("complaint"))
	v, err := s.store.CreateVisit(pid, doc.ID, doc.DepartmentID, complaint)
	if err != nil {
		http.Redirect(w, r, "/app/doctor?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	if _, err := s.store.CreateBill(v.ID, pid, "Outpatient consultation", 5000); err != nil {
		logging.L.Warn().Err(err).Msg("failed to auto-create bill for visit")
	}
	http.Redirect(w, r, "/app/doctor?ok=visit", http.StatusSeeOther)
}

func (s *Server) DoctorAddRecord(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	u := userFrom(r)
	_ = r.ParseForm()
	vid := strings.TrimSpace(r.PostFormValue("visit_id"))
	content := strings.TrimSpace(r.PostFormValue("content"))
	if err := s.store.AddMedicalRecord(vid, "doctor", u.ID, content); err != nil {
		http.Redirect(w, r, "/app/doctor?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/app/doctor?ok=emr", http.StatusSeeOther)
}

// --- nurse ---

func (s *Server) NurseHome(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	u := userFrom(r)
	nu, ok := s.store.NurseByUserID(u.ID)
	if !ok {
		http.Error(w, "no nurse profile", http.StatusForbidden)
		return
	}
	s.renderLayout(w, "nurse", s.nurseHomeData(u, nu, r))
}

func firstName(usr *models.User) string {
	if usr.DisplayName != "" {
		return usr.DisplayName
	}
	return usr.Username
}

func (s *Server) NurseAddRecord(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	u := userFrom(r)
	_ = r.ParseForm()
	vid := strings.TrimSpace(r.PostFormValue("visit_id"))
	content := strings.TrimSpace(r.PostFormValue("content"))
	if err := s.store.AddMedicalRecord(vid, "nurse", u.ID, content); err != nil {
		http.Redirect(w, r, "/app/nurse?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/app/nurse?ok=1", http.StatusSeeOther)
}

// --- patient ---

func (s *Server) PatientHome(w http.ResponseWriter, r *http.Request) {
	if !onlyGET(w, r) {
		return
	}
	u := userFrom(r)
	pat, ok := s.store.PatientByUserID(u.ID)
	if !ok {
		http.Error(w, "no patient profile", http.StatusForbidden)
		return
	}
	s.renderLayout(w, "patient", s.patientHomeData(u, pat, r))
}

func (s *Server) PatientBook(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	u := userFrom(r)
	pat, ok := s.store.PatientByUserID(u.ID)
	if !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	_ = r.ParseForm()
	did := strings.TrimSpace(r.PostFormValue("doctor_id"))
	raw := r.PostFormValue("scheduled")
	note := strings.TrimSpace(r.PostFormValue("note"))
	at, err := time.ParseInLocation("2006-01-02T15:04", raw, time.Local)
	if err != nil {
		http.Redirect(w, r, "/app/patient?err=time", http.StatusSeeOther)
		return
	}
	if err := s.store.AddAppointment(pat.ID, did, at, note); err != nil {
		http.Redirect(w, r, "/app/patient?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/app/patient?ok=appt", http.StatusSeeOther)
}

func (s *Server) PatientPay(w http.ResponseWriter, r *http.Request) {
	if !onlyPOST(w, r) {
		return
	}
	u := userFrom(r)
	pat, ok := s.store.PatientByUserID(u.ID)
	if !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	_ = r.ParseForm()
	bid := strings.TrimSpace(r.PostFormValue("bill_id"))
	if !s.patientOwnsBill(pat.ID, bid) {
		http.Redirect(w, r, "/app/patient?err=bill", http.StatusSeeOther)
		return
	}
	if err := s.store.PayBill(bid); err != nil {
		http.Redirect(w, r, "/app/patient?err="+url.QueryEscape(err.Error()), http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/app/patient?ok=pay", http.StatusSeeOther)
}

func (s *Server) patientOwnsBill(patientProfileID, billID string) bool {
	for _, b := range s.store.ListBillsForPatient(patientProfileID) {
		if b.ID == billID && b.PatientID == patientProfileID {
			return true
		}
	}
	return false
}
