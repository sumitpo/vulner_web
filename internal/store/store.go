package store

import (
	"time"

	"hospital/internal/models"
)

// Store is the persistence API used by HTTP handlers (memory or SQLite).
type Store interface {
	Close() error

	CreateUser(username, plainPassword string, role models.Role, displayName string) (*models.User, error)
	Authenticate(username, password string) (*models.User, error)
	UserByID(id string) (*models.User, bool)
	AllUsers() []models.User

	CreateSession(userID string) string
	SessionUser(sessionToken string) (*models.User, bool)
	Logout(sessionToken string)

	AddDepartment(name string) string
	ListDepartments() []models.Department

	AddDoctor(userID, deptID, specialty string) (string, error)
	AddNurse(userID, deptID string) (string, error)
	AddPatientProfile(userID, phone, recordNo string) (string, error)
	ListDoctors() []models.Doctor
	ListNurses() []models.Nurse
	ListPatients() []models.Patient
	DoctorByUserID(uid string) (*models.Doctor, bool)
	NurseByUserID(uid string) (*models.Nurse, bool)
	PatientByUserID(uid string) (*models.Patient, bool)
	DoctorByID(id string) (*models.Doctor, bool)
	PatientByID(id string) (*models.Patient, bool)
	DepartmentName(id string) string
	DisplayNameForUser(uid string) string

	AddAppointment(patientID, doctorID string, when time.Time, note string) error
	ListAppointments() []models.Appointment
	ListAppointmentsForDoctor(doctorProfileID string) []models.Appointment
	ListAppointmentsForPatient(patientProfileID string) []models.Appointment

	CreateVisit(patientID, doctorProfileID, deptID, complaint string) (*models.Visit, error)
	ListVisits() []models.Visit
	ListVisitsForDoctor(doctorProfileID string) []models.Visit
	ListVisitsForPatient(patientProfileID string) []models.Visit
	VisitByID(id string) (*models.Visit, bool)
	AddMedicalRecord(visitID, kind, authorUserID, content string) error
	ListRecordsForVisit(visitID string) []models.MedicalRecord
	ListRecords() []models.MedicalRecord

	CreateBill(visitID, patientID, title string, amountCent int64) (string, error)
	ListBillsForPatient(patientProfileID string) []models.Bill
	ListBills() []models.Bill
	PayBill(billID string) error

	Reset()
}
