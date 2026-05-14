package models

import "time"

// Role is the permission primitive.
type Role string

const (
	RoleAdmin   Role = "admin"
	RoleDoctor  Role = "doctor"
	RoleNurse   Role = "nurse"
	RolePatient Role = "patient"
)

// User is a login account; business profiles link via Doctor/Nurse/Patient.
type User struct {
	ID           string
	Username     string
	PasswordHash string
	Role         Role
	DisplayName  string
	CreatedAt    time.Time
}

// Department is a clinical department unit.
type Department struct {
	ID        string
	Name      string
	CreatedAt time.Time
}

// Doctor is a doctor profile.
type Doctor struct {
	ID            string
	UserID        string
	DepartmentID  string
	Specialty     string
	CreatedAt     time.Time
}

// Nurse is a nurse profile.
type Nurse struct {
	ID           string
	UserID       string
	DepartmentID string
	CreatedAt    time.Time
}

// Patient is a patient profile (includes chart number, etc.).
type Patient struct {
	ID         string
	UserID     string
	RecordNo   string
	Phone      string
	CreatedAt  time.Time
}

// Appointment is a scheduled slot.
type Appointment struct {
	ID        string
	PatientID string
	DoctorID  string
	Scheduled time.Time
	Note      string
	Status    string // scheduled | cancelled | done
	CreatedAt time.Time
}

// Visit is one outpatient encounter.
type Visit struct {
	ID              string
	PatientID       string
	DoctorID        string
	DepartmentID    string
	ChiefComplaint  string
	Status          string // open | closed
	StartedAt       time.Time
	ClosedAt        *time.Time
	CreatedAt       time.Time
}

// MedicalRecord is EMR content (physician or nursing note).
type MedicalRecord struct {
	ID           string
	VisitID      string
	Kind         string // doctor | nurse
	AuthorUserID string
	Content      string
	CreatedAt    time.Time
}

// Bill is a billing line item.
type Bill struct {
	ID         string
	VisitID    string
	PatientID  string
	Title      string
	AmountCent int64
	Status     string // unpaid | paid
	CreatedAt  time.Time
	PaidAt     *time.Time
}
