package handlers

import (
	"hospital/internal/models"
)

// publicHomeData builds guest-visible directory (no auth).
func (s *Server) publicHomeData() map[string]any {
	depts := s.store.ListDepartments()

	type docRow struct {
		models.Doctor
		DeptName    string
		DisplayName string
	}
	var docs []docRow
	for _, d := range s.store.ListDoctors() {
		docs = append(docs, docRow{
			Doctor:      d,
			DeptName:    s.store.DepartmentName(d.DepartmentID),
			DisplayName: s.store.DisplayNameForUser(d.UserID),
		})
	}

	type nurseRow struct {
		models.Nurse
		DeptName    string
		DisplayName string
	}
	var nurses []nurseRow
	for _, n := range s.store.ListNurses() {
		nurses = append(nurses, nurseRow{
			Nurse:       n,
			DeptName:    s.store.DepartmentName(n.DepartmentID),
			DisplayName: s.store.DisplayNameForUser(n.UserID),
		})
	}

	return map[string]any{
		"Departments": depts,
		"Doctors":     docs,
		"Nurses":      nurses,
	}
}
