package handlers

import (
	"fmt"
	"net/http"
	"time"

	"hospital/internal/models"
)

type doctorVisitRow struct {
	models.Visit
	PatientName string
}

type doctorApptRow struct {
	models.Appointment
	PatientName string
}

type patientPickerOpt struct {
	ID    string
	Label string
}

func (s *Server) doctorHomeData(u *models.User, doc *models.Doctor, r *http.Request) map[string]any {
	return map[string]any{
		"User":       u,
		"Doctor":     doc,
		"DeptName":   s.store.DepartmentName(doc.DepartmentID),
		"Appts":      s.doctorApptRows(doc.ID),
		"Visits":     s.doctorVisitRows(doc.ID),
		"PatientSel": s.patientPickerOptions(),
		"Error":      r.URL.Query().Get("err"),
		"Flash":      r.URL.Query().Get("ok"),
	}
}

func (s *Server) doctorVisitRows(doctorProfileID string) []doctorVisitRow {
	var out []doctorVisitRow
	for _, v := range s.store.ListVisitsForDoctor(doctorProfileID) {
		pn := ""
		if p, ok := s.store.PatientByID(v.PatientID); ok {
			if usr, ok2 := s.store.UserByID(p.UserID); ok2 {
				pn = usr.DisplayName
				if pn == "" {
					pn = usr.Username
				}
			}
		}
		out = append(out, doctorVisitRow{Visit: v, PatientName: pn})
	}
	return out
}

func (s *Server) doctorApptRows(doctorProfileID string) []doctorApptRow {
	var out []doctorApptRow
	for _, a := range s.store.ListAppointmentsForDoctor(doctorProfileID) {
		pn := ""
		if p, ok := s.store.PatientByID(a.PatientID); ok {
			if usr, ok2 := s.store.UserByID(p.UserID); ok2 {
				pn = firstName(usr)
			}
		}
		out = append(out, doctorApptRow{Appointment: a, PatientName: pn})
	}
	return out
}

func (s *Server) patientPickerOptions() []patientPickerOpt {
	var out []patientPickerOpt
	for _, p := range s.store.ListPatients() {
		lb := p.RecordNo
		if u, ok := s.store.UserByID(p.UserID); ok {
			lb = firstName(u) + " · chart " + p.RecordNo
		}
		out = append(out, patientPickerOpt{ID: p.ID, Label: lb})
	}
	return out
}

type nurseVisitRow struct {
	ID             string
	PatientName    string
	DoctorName     string
	ChiefComplaint string
	StartedAt      time.Time
}

func (s *Server) nurseHomeData(u *models.User, nu *models.Nurse, r *http.Request) map[string]any {
	return map[string]any{
		"User":     u,
		"Nurse":    nu,
		"DeptName": s.store.DepartmentName(nu.DepartmentID),
		"Visits":   s.nurseVisitRows(),
		"Error":    r.URL.Query().Get("err"),
		"Flash":    r.URL.Query().Get("ok"),
	}
}

func (s *Server) nurseVisitRows() []nurseVisitRow {
	var rows []nurseVisitRow
	for _, v := range s.store.ListVisits() {
		pn, dn := "?", "?"
		if p, ok := s.store.PatientByID(v.PatientID); ok {
			if usr, ok2 := s.store.UserByID(p.UserID); ok2 {
				pn = firstName(usr)
			}
		}
		if d, ok := s.store.DoctorByID(v.DoctorID); ok {
			dn = s.store.DisplayNameForUser(d.UserID)
		}
		rows = append(rows, nurseVisitRow{
			ID: v.ID, PatientName: pn, DoctorName: dn,
			ChiefComplaint: v.ChiefComplaint, StartedAt: v.StartedAt,
		})
	}
	return rows
}

type patientApptVM struct {
	models.Appointment
	DoctorName string
}

type patientBillVM struct {
	models.Bill
	AmountYuan string
}

type patientDoctorOpt struct {
	ID    string
	Label string
}

func (s *Server) patientHomeData(u *models.User, pat *models.Patient, r *http.Request) map[string]any {
	pid := pat.ID
	return map[string]any{
		"User":    u,
		"Patient": pat,
		"Appts":   s.patientApptRows(pid),
		"Visits":  s.store.ListVisitsForPatient(pid),
		"Bills":   s.patientBillRows(pid),
		"Doctors": s.patientDoctorOptions(),
		"Error":   r.URL.Query().Get("err"),
		"Flash":   r.URL.Query().Get("ok"),
	}
}

func (s *Server) patientDoctorOptions() []patientDoctorOpt {
	var out []patientDoctorOpt
	for _, d := range s.store.ListDoctors() {
		out = append(out, patientDoctorOpt{
			ID: d.ID,
			Label: fmt.Sprintf("%s · %s (%s)",
				s.store.DisplayNameForUser(d.UserID), d.Specialty, d.ID),
		})
	}
	return out
}

func (s *Server) patientApptRows(patientProfileID string) []patientApptVM {
	var appts []patientApptVM
	for _, a := range s.store.ListAppointmentsForPatient(patientProfileID) {
		dn := ""
		if d, ok := s.store.DoctorByID(a.DoctorID); ok {
			dn = s.store.DisplayNameForUser(d.UserID)
		}
		appts = append(appts, patientApptVM{Appointment: a, DoctorName: dn})
	}
	return appts
}

func (s *Server) patientBillRows(patientProfileID string) []patientBillVM {
	var bills []patientBillVM
	for _, b := range s.store.ListBillsForPatient(patientProfileID) {
		bills = append(bills, patientBillVM{
			Bill:       b,
			AmountYuan: fmt.Sprintf("%.2f", float64(b.AmountCent)/100),
		})
	}
	return bills
}
