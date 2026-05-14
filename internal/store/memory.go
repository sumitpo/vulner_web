package store

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"hospital/internal/models"

	"golang.org/x/crypto/bcrypt"
)

// Memory is in-process storage for demos; wiped on restart. Sessions are not persisted.
type Memory struct {
	mu sync.RWMutex

	users         []models.User
	sessions      map[string]sessionEntry
	departments   []models.Department
	doctors       []models.Doctor
	nurses        []models.Nurse
	patients      []models.Patient
	appointments  []models.Appointment
	visits        []models.Visit
	records       []models.MedicalRecord
	bills         []models.Bill

	nextUser   int
	nextDept   int
	nextDoc    int
	nextNurse  int
	nextPat    int
	nextAppt   int
	nextVisit  int
	nextRec    int
	nextBill   int
}

type sessionEntry struct {
	userID string
	exp    time.Time
}

const sessionTTL = 24 * time.Hour

// NewMemory returns an empty store and optionally creates bootstrap admin from env (no hardcoded business rows).
func NewMemory() *Memory {
	m := &Memory{
		sessions: make(map[string]sessionEntry),
	}
	m.bootstrapAdminFromEnv()
	return m
}

func (m *Memory) bootstrapAdminFromEnv() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bootstrapAdminUnsafe()
}

func (m *Memory) bootstrapAdminUnsafe() {
	u := strings.TrimSpace(os.Getenv("HOSPITAL_BOOTSTRAP_USER"))
	p := os.Getenv("HOSPITAL_BOOTSTRAP_PASSWORD")
	if u == "" || p == "" {
		return
	}
	for _, x := range m.users {
		if x.Username == u {
			return
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return
	}
	m.nextUser++
	id := fmt.Sprintf("user-%d", m.nextUser)
	m.users = append(m.users, models.User{
		ID: id, Username: u, PasswordHash: string(hash),
		Role: models.RoleAdmin, DisplayName: "System administrator",
		CreatedAt: time.Now(),
	})
}

// --- users and sessions ---

func (m *Memory) CreateUser(username, plainPassword string, role models.Role, displayName string) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Username == username {
			return nil, fmt.Errorf("username already exists")
		}
	}
	m.nextUser++
	id := fmt.Sprintf("user-%d", m.nextUser)
	u := models.User{
		ID: id, Username: username, PasswordHash: string(hash),
		Role: role, DisplayName: displayName, CreatedAt: time.Now(),
	}
	m.users = append(m.users, u)
	return &u, nil
}

func (m *Memory) Authenticate(username, password string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.users {
		u := &m.users[i]
		if u.Username != username {
			continue
		}
		if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
			return nil, fmt.Errorf("invalid username or password")
		}
		cp := *u
		return &cp, nil
	}
	return nil, fmt.Errorf("invalid username or password")
}

func (m *Memory) UserByID(id string) (*models.User, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.users {
		if m.users[i].ID == id {
			cp := m.users[i]
			return &cp, true
		}
	}
	return nil, false
}

func (m *Memory) AllUsers() []models.User {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.User, len(m.users))
	copy(out, m.users)
	return out
}

func (m *Memory) CreateSession(userID string) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[tok] = sessionEntry{userID: userID, exp: time.Now().Add(sessionTTL)}
	return tok
}

func (m *Memory) SessionUser(sessionToken string) (*models.User, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	se, ok := m.sessions[sessionToken]
	if !ok || time.Now().After(se.exp) {
		delete(m.sessions, sessionToken)
		return nil, false
	}
	for i := range m.users {
		if m.users[i].ID == se.userID {
			cp := m.users[i]
			return &cp, true
		}
	}
	return nil, false
}

func (m *Memory) Logout(sessionToken string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, sessionToken)
}

// --- departments ---

func (m *Memory) AddDepartment(name string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextDept++
	id := fmt.Sprintf("dept-%d", m.nextDept)
	m.departments = append(m.departments, models.Department{ID: id, Name: name, CreatedAt: time.Now()})
	return id
}

func (m *Memory) ListDepartments() []models.Department {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Department, len(m.departments))
	copy(out, m.departments)
	return out
}

// --- staff profiles ---

func (m *Memory) AddDoctor(userID, deptID, specialty string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.userRoleUnlocked(userID, models.RoleDoctor) {
		return "", errors.New("user is not a doctor role")
	}
	if !m.hasDeptUnlocked(deptID) {
		return "", errors.New("department not found")
	}
	m.nextDoc++
	id := fmt.Sprintf("doc-%d", m.nextDoc)
	m.doctors = append(m.doctors, models.Doctor{
		ID: id, UserID: userID, DepartmentID: deptID, Specialty: specialty, CreatedAt: time.Now(),
	})
	return id, nil
}

func (m *Memory) AddNurse(userID, deptID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.userRoleUnlocked(userID, models.RoleNurse) {
		return "", errors.New("user is not a nurse role")
	}
	if !m.hasDeptUnlocked(deptID) {
		return "", errors.New("department not found")
	}
	m.nextNurse++
	id := fmt.Sprintf("nurse-%d", m.nextNurse)
	m.nurses = append(m.nurses, models.Nurse{
		ID: id, UserID: userID, DepartmentID: deptID, CreatedAt: time.Now(),
	})
	return id, nil
}

func (m *Memory) AddPatientProfile(userID, phone, recordNo string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.userRoleUnlocked(userID, models.RolePatient) {
		return "", errors.New("user is not a patient role")
	}
	m.nextPat++
	id := fmt.Sprintf("pat-%d", m.nextPat)
	if recordNo == "" {
		recordNo = fmt.Sprintf("MR-%d-%d", m.nextPat, time.Now().Unix()%100000)
	}
	m.patients = append(m.patients, models.Patient{
		ID: id, UserID: userID, RecordNo: recordNo, Phone: phone, CreatedAt: time.Now(),
	})
	return id, nil
}

func (m *Memory) ListDoctors() []models.Doctor {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Doctor, len(m.doctors))
	copy(out, m.doctors)
	return out
}

func (m *Memory) ListNurses() []models.Nurse {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Nurse, len(m.nurses))
	copy(out, m.nurses)
	return out
}

func (m *Memory) ListPatients() []models.Patient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Patient, len(m.patients))
	copy(out, m.patients)
	return out
}

func (m *Memory) DoctorByUserID(uid string) (*models.Doctor, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.doctors {
		if m.doctors[i].UserID == uid {
			cp := m.doctors[i]
			return &cp, true
		}
	}
	return nil, false
}

func (m *Memory) NurseByUserID(uid string) (*models.Nurse, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.nurses {
		if m.nurses[i].UserID == uid {
			cp := m.nurses[i]
			return &cp, true
		}
	}
	return nil, false
}

func (m *Memory) PatientByUserID(uid string) (*models.Patient, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.patients {
		if m.patients[i].UserID == uid {
			cp := m.patients[i]
			return &cp, true
		}
	}
	return nil, false
}

func (m *Memory) DepartmentName(id string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, d := range m.departments {
		if d.ID == id {
			return d.Name
		}
	}
	return id
}

func (m *Memory) DisplayNameForUser(uid string) string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, u := range m.users {
		if u.ID == uid {
			if u.DisplayName != "" {
				return u.DisplayName
			}
			return u.Username
		}
	}
	return uid
}

// --- appointments ---

func (m *Memory) AddAppointment(patientID, doctorID string, when time.Time, note string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.hasPatientUnlocked(patientID) || !m.hasDoctorUnlocked(doctorID) {
		return fmt.Errorf("patient or doctor not found")
	}
	m.nextAppt++
	id := fmt.Sprintf("appt-%d", m.nextAppt)
	m.appointments = append(m.appointments, models.Appointment{
		ID: id, PatientID: patientID, DoctorID: doctorID,
		Scheduled: when, Note: note, Status: "scheduled", CreatedAt: time.Now(),
	})
	return nil
}

func (m *Memory) ListAppointments() []models.Appointment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Appointment, len(m.appointments))
	copy(out, m.appointments)
	return out
}

func (m *Memory) ListAppointmentsForDoctor(doctorProfileID string) []models.Appointment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []models.Appointment
	for _, a := range m.appointments {
		if a.DoctorID == doctorProfileID {
			out = append(out, a)
		}
	}
	return out
}

func (m *Memory) ListAppointmentsForPatient(patientProfileID string) []models.Appointment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []models.Appointment
	for _, a := range m.appointments {
		if a.PatientID == patientProfileID {
			out = append(out, a)
		}
	}
	return out
}

func (m *Memory) DoctorByID(id string) (*models.Doctor, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.doctors {
		if m.doctors[i].ID == id {
			cp := m.doctors[i]
			return &cp, true
		}
	}
	return nil, false
}

// --- visits and EMR ---

func (m *Memory) CreateVisit(patientID, doctorProfileID, deptID, complaint string) (*models.Visit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.hasPatientUnlocked(patientID) || !m.hasDoctorUnlocked(doctorProfileID) {
		return nil, errors.New("patient or doctor not found")
	}
	if !m.hasDeptUnlocked(deptID) {
		return nil, errors.New("department not found")
	}
	m.nextVisit++
	id := fmt.Sprintf("visit-%d", m.nextVisit)
	v := models.Visit{
		ID: id, PatientID: patientID, DoctorID: doctorProfileID, DepartmentID: deptID,
		ChiefComplaint: complaint, Status: "open", StartedAt: time.Now(), CreatedAt: time.Now(),
	}
	m.visits = append(m.visits, v)
	return &v, nil
}

func (m *Memory) ListVisits() []models.Visit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Visit, len(m.visits))
	copy(out, m.visits)
	return out
}

func (m *Memory) ListVisitsForDoctor(doctorProfileID string) []models.Visit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []models.Visit
	for _, v := range m.visits {
		if v.DoctorID == doctorProfileID {
			out = append(out, v)
		}
	}
	return out
}

func (m *Memory) ListVisitsForPatient(patientProfileID string) []models.Visit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []models.Visit
	for _, v := range m.visits {
		if v.PatientID == patientProfileID {
			out = append(out, v)
		}
	}
	return out
}

func (m *Memory) AddMedicalRecord(visitID, kind, authorUserID, content string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.hasVisitUnlocked(visitID) {
		return errors.New("visit not found")
	}
	m.nextRec++
	id := fmt.Sprintf("emr-%d", m.nextRec)
	m.records = append(m.records, models.MedicalRecord{
		ID: id, VisitID: visitID, Kind: kind, AuthorUserID: authorUserID,
		Content: content, CreatedAt: time.Now(),
	})
	return nil
}

func (m *Memory) ListRecordsForVisit(visitID string) []models.MedicalRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []models.MedicalRecord
	for _, r := range m.records {
		if r.VisitID == visitID {
			out = append(out, r)
		}
	}
	return out
}

func (m *Memory) ListRecords() []models.MedicalRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.MedicalRecord, len(m.records))
	copy(out, m.records)
	return out
}

// --- billing ---

func (m *Memory) CreateBill(visitID, patientID, title string, amountCent int64) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.hasVisitUnlocked(visitID) || !m.hasPatientUnlocked(patientID) {
		return "", errors.New("visit or patient not found")
	}
	m.nextBill++
	id := fmt.Sprintf("bill-%d", m.nextBill)
	m.bills = append(m.bills, models.Bill{
		ID: id, VisitID: visitID, PatientID: patientID, Title: title,
		AmountCent: amountCent, Status: "unpaid", CreatedAt: time.Now(),
	})
	return id, nil
}

func (m *Memory) ListBillsForPatient(patientProfileID string) []models.Bill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []models.Bill
	for _, b := range m.bills {
		if b.PatientID == patientProfileID {
			out = append(out, b)
		}
	}
	return out
}

func (m *Memory) ListBills() []models.Bill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Bill, len(m.bills))
	copy(out, m.bills)
	return out
}

func (m *Memory) PayBill(billID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.bills {
		if m.bills[i].ID != billID {
			continue
		}
		if m.bills[i].Status == "paid" {
			return errors.New("already paid")
		}
		now := time.Now()
		m.bills[i].Status = "paid"
		m.bills[i].PaidAt = &now
		return nil
	}
	return errors.New("bill not found")
}

func (m *Memory) VisitByID(id string) (*models.Visit, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.visits {
		if m.visits[i].ID == id {
			cp := m.visits[i]
			return &cp, true
		}
	}
	return nil, false
}

func (m *Memory) PatientByID(id string) (*models.Patient, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.patients {
		if m.patients[i].ID == id {
			cp := m.patients[i]
			return &cp, true
		}
	}
	return nil, false
}

// helpers unlocked

func (m *Memory) userRoleUnlocked(uid string, role models.Role) bool {
	for _, u := range m.users {
		if u.ID == uid && u.Role == role {
			return true
		}
	}
	return false
}

func (m *Memory) hasDeptUnlocked(id string) bool {
	for _, d := range m.departments {
		if d.ID == id {
			return true
		}
	}
	return false
}

func (m *Memory) hasPatientUnlocked(id string) bool {
	for _, p := range m.patients {
		if p.ID == id {
			return true
		}
	}
	return false
}

func (m *Memory) hasDoctorUnlocked(id string) bool {
	for _, d := range m.doctors {
		if d.ID == id {
			return true
		}
	}
	return false
}

func (m *Memory) hasVisitUnlocked(id string) bool {
	for _, v := range m.visits {
		if v.ID == id {
			return true
		}
	}
	return false
}

// Reset clears all domain data and sessions, then reapplies bootstrap admin from env.
func (m *Memory) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users = nil
	m.departments = nil
	m.doctors = nil
	m.nurses = nil
	m.patients = nil
	m.appointments = nil
	m.visits = nil
	m.records = nil
	m.bills = nil
	m.sessions = make(map[string]sessionEntry)
	m.nextUser = 0
	m.nextDept = 0
	m.nextDoc = 0
	m.nextNurse = 0
	m.nextPat = 0
	m.nextAppt = 0
	m.nextVisit = 0
	m.nextRec = 0
	m.nextBill = 0
	m.bootstrapAdminUnsafe()
}

// Close releases no resources for the in-memory store.
func (m *Memory) Close() error { return nil }

var _ Store = (*Memory)(nil)
