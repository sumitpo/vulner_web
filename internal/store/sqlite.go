package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"hospital/internal/models"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

// SQLite persists domain data and sessions. Uses a single write connection (embedded semantics).
type SQLite struct {
	db *sql.DB
}

// NewSQLite opens (or creates) a SQLite file, runs migrations, and bootstraps admin from env if needed.
func NewSQLite(path string) (*SQLite, error) {
	if dir := filepath.Dir(path); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
	}
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	s := &SQLite{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.bootstrapAdminTx(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLite) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta (
			k TEXT PRIMARY KEY,
			v INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			role TEXT NOT NULL,
			display_name TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expires_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS departments (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS doctors (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			department_id TEXT NOT NULL,
			specialty TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS nurses (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			department_id TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS patients (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			record_no TEXT NOT NULL,
			phone TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS appointments (
			id TEXT PRIMARY KEY,
			patient_id TEXT NOT NULL,
			doctor_id TEXT NOT NULL,
			scheduled TEXT NOT NULL,
			note TEXT NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS visits (
			id TEXT PRIMARY KEY,
			patient_id TEXT NOT NULL,
			doctor_id TEXT NOT NULL,
			department_id TEXT NOT NULL,
			chief_complaint TEXT NOT NULL,
			status TEXT NOT NULL,
			started_at TEXT NOT NULL,
			closed_at TEXT,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS medical_records (
			id TEXT PRIMARY KEY,
			visit_id TEXT NOT NULL,
			kind TEXT NOT NULL,
			author_user_id TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS bills (
			id TEXT PRIMARY KEY,
			visit_id TEXT NOT NULL,
			patient_id TEXT NOT NULL,
			title TEXT NOT NULL,
			amount_cent INTEGER NOT NULL,
			status TEXT NOT NULL,
			created_at TEXT NOT NULL,
			paid_at TEXT
		)`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return err
		}
	}
	// Seed meta counters (first id will be *-1 after increment).
	keys := []string{"user", "dept", "doc", "nurse", "pat", "appt", "visit", "emr", "bill"}
	for _, k := range keys {
		if _, err := s.db.Exec(`INSERT OR IGNORE INTO meta(k,v) VALUES(?,0)`, k); err != nil {
			return err
		}
	}
	return nil
}

func (s *SQLite) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLite) nextSeq(key string) (int, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var v int
	if err := tx.QueryRow(`UPDATE meta SET v = v + 1 WHERE k = ? RETURNING v`, key).Scan(&v); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return v, nil
}

func tfmt(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func tparse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, errors.New("empty time")
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Parse(time.RFC3339, s)
	}
	return t, nil
}

// --- users ---

func (s *SQLite) bootstrapAdminTx() error {
	u := strings.TrimSpace(os.Getenv("HOSPITAL_BOOTSTRAP_USER"))
	p := os.Getenv("HOSPITAL_BOOTSTRAP_PASSWORD")
	if u == "" || p == "" {
		return nil
	}
	var n int
	err := s.db.QueryRow(`SELECT COUNT(1) FROM users WHERE username = ?`, u).Scan(&n)
	if err != nil || n > 0 {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	seq, err := s.nextSeq("user")
	if err != nil {
		return err
	}
	id := fmt.Sprintf("user-%d", seq)
	_, err = s.db.Exec(`INSERT INTO users(id,username,password_hash,role,display_name,created_at) VALUES(?,?,?,?,?,?)`,
		id, u, string(hash), string(models.RoleAdmin), "System administrator", tfmt(time.Now()))
	return err
}

func (s *SQLite) CreateUser(username, plainPassword string, role models.Role, displayName string) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	var n int
	err = tx.QueryRow(`SELECT COUNT(1) FROM users WHERE username = ?`, username).Scan(&n)
	if err != nil {
		return nil, err
	}
	if n > 0 {
		return nil, fmt.Errorf("username already exists")
	}
	var seq int
	if err := tx.QueryRow(`UPDATE meta SET v = v + 1 WHERE k = 'user' RETURNING v`).Scan(&seq); err != nil {
		return nil, err
	}
	id := fmt.Sprintf("user-%d", seq)
	now := time.Now()
	_, err = tx.Exec(`INSERT INTO users(id,username,password_hash,role,display_name,created_at) VALUES(?,?,?,?,?,?)`,
		id, username, string(hash), string(role), displayName, tfmt(now))
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	u := models.User{ID: id, Username: username, PasswordHash: string(hash), Role: role, DisplayName: displayName, CreatedAt: now}
	return &u, nil
}

func (s *SQLite) Authenticate(username, password string) (*models.User, error) {
	var id, hash, role, display, cat string
	err := s.db.QueryRow(
		`SELECT id, password_hash, role, display_name, created_at FROM users WHERE username = ?`, username,
	).Scan(&id, &hash, &role, &display, &cat)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("invalid username or password")
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return nil, fmt.Errorf("invalid username or password")
	}
	ct, _ := tparse(cat)
	u := models.User{ID: id, Username: username, PasswordHash: hash, Role: models.Role(role), DisplayName: display, CreatedAt: ct}
	return &u, nil
}

func (s *SQLite) UserByID(userID string) (*models.User, bool) {
	var id, username, hash, role, display, cat string
	err := s.db.QueryRow(
		`SELECT id, username, password_hash, role, display_name, created_at FROM users WHERE id = ?`, userID,
	).Scan(&id, &username, &hash, &role, &display, &cat)
	if err != nil {
		return nil, false
	}
	ct, _ := tparse(cat)
	u := models.User{ID: id, Username: username, PasswordHash: hash, Role: models.Role(role), DisplayName: display, CreatedAt: ct}
	return &u, true
}

func (s *SQLite) AllUsers() []models.User {
	rows, err := s.db.Query(`SELECT id, username, password_hash, role, display_name, created_at FROM users ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []models.User
	for rows.Next() {
		var u models.User
		var cat string
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.DisplayName, &cat); err != nil {
			continue
		}
		u.CreatedAt, _ = tparse(cat)
		out = append(out, u)
	}
	return out
}

func (s *SQLite) CreateSession(userID string) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	tok := hex.EncodeToString(b)
	exp := time.Now().Add(sessionTTL).Unix()
	_, _ = s.db.Exec(`INSERT OR REPLACE INTO sessions(token,user_id,expires_at) VALUES(?,?,?)`, tok, userID, exp)
	return tok
}

func (s *SQLite) SessionUser(sessionToken string) (*models.User, bool) {
	var uid string
	var exp int64
	err := s.db.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, sessionToken).Scan(&uid, &exp)
	if err != nil || time.Now().Unix() > exp {
		if err == nil {
			_, _ = s.db.Exec(`DELETE FROM sessions WHERE token = ?`, sessionToken)
		}
		return nil, false
	}
	return s.UserByID(uid)
}

func (s *SQLite) Logout(sessionToken string) {
	_, _ = s.db.Exec(`DELETE FROM sessions WHERE token = ?`, sessionToken)
}

// --- departments ---

func (s *SQLite) AddDepartment(name string) string {
	seq, err := s.nextSeq("dept")
	if err != nil {
		return ""
	}
	id := fmt.Sprintf("dept-%d", seq)
	_, _ = s.db.Exec(`INSERT INTO departments(id,name,created_at) VALUES(?,?,?)`, id, name, tfmt(time.Now()))
	return id
}

func (s *SQLite) ListDepartments() []models.Department {
	rows, err := s.db.Query(`SELECT id, name, created_at FROM departments ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []models.Department
	for rows.Next() {
		var d models.Department
		var cat string
		if err := rows.Scan(&d.ID, &d.Name, &cat); err != nil {
			continue
		}
		d.CreatedAt, _ = tparse(cat)
		out = append(out, d)
	}
	return out
}

func (s *SQLite) userRole(uid string, role models.Role) bool {
	var r string
	err := s.db.QueryRow(`SELECT role FROM users WHERE id = ?`, uid).Scan(&r)
	return err == nil && r == string(role)
}

func (s *SQLite) hasDept(id string) bool {
	var n int64
	err := s.db.QueryRow(`SELECT COUNT(1) FROM departments WHERE id = ?`, id).Scan(&n)
	return err == nil && n > 0
}

func (s *SQLite) AddDoctor(userID, deptID, specialty string) (string, error) {
	if !s.userRole(userID, models.RoleDoctor) {
		return "", errors.New("user is not a doctor role")
	}
	if !s.hasDept(deptID) {
		return "", errors.New("department not found")
	}
	seq, err := s.nextSeq("doc")
	if err != nil {
		return "", err
	}
	id := fmt.Sprintf("doc-%d", seq)
	_, err = s.db.Exec(`INSERT INTO doctors(id,user_id,department_id,specialty,created_at) VALUES(?,?,?,?,?)`,
		id, userID, deptID, specialty, tfmt(time.Now()))
	return id, err
}

func (s *SQLite) AddNurse(userID, deptID string) (string, error) {
	if !s.userRole(userID, models.RoleNurse) {
		return "", errors.New("user is not a nurse role")
	}
	if !s.hasDept(deptID) {
		return "", errors.New("department not found")
	}
	seq, err := s.nextSeq("nurse")
	if err != nil {
		return "", err
	}
	id := fmt.Sprintf("nurse-%d", seq)
	_, err = s.db.Exec(`INSERT INTO nurses(id,user_id,department_id,created_at) VALUES(?,?,?,?)`,
		id, userID, deptID, tfmt(time.Now()))
	return id, err
}

func (s *SQLite) AddPatientProfile(userID, phone, recordNo string) (string, error) {
	if !s.userRole(userID, models.RolePatient) {
		return "", errors.New("user is not a patient role")
	}
	seq, err := s.nextSeq("pat")
	if err != nil {
		return "", err
	}
	id := fmt.Sprintf("pat-%d", seq)
	if recordNo == "" {
		recordNo = fmt.Sprintf("MR-%d-%d", seq, time.Now().Unix()%100000)
	}
	_, err = s.db.Exec(`INSERT INTO patients(id,user_id,record_no,phone,created_at) VALUES(?,?,?,?,?)`,
		id, userID, recordNo, phone, tfmt(time.Now()))
	return id, err
}

func scanDoctors(rows *sql.Rows) []models.Doctor {
	defer rows.Close()
	var out []models.Doctor
	for rows.Next() {
		var d models.Doctor
		var cat string
		if err := rows.Scan(&d.ID, &d.UserID, &d.DepartmentID, &d.Specialty, &cat); err != nil {
			continue
		}
		d.CreatedAt, _ = tparse(cat)
		out = append(out, d)
	}
	return out
}

func (s *SQLite) ListDoctors() []models.Doctor {
	rows, err := s.db.Query(`SELECT id, user_id, department_id, specialty, created_at FROM doctors ORDER BY id`)
	if err != nil {
		return nil
	}
	return scanDoctors(rows)
}

func (s *SQLite) ListNurses() []models.Nurse {
	rows, err := s.db.Query(`SELECT id, user_id, department_id, created_at FROM nurses ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []models.Nurse
	for rows.Next() {
		var n models.Nurse
		var cat string
		if err := rows.Scan(&n.ID, &n.UserID, &n.DepartmentID, &cat); err != nil {
			continue
		}
		n.CreatedAt, _ = tparse(cat)
		out = append(out, n)
	}
	return out
}

func (s *SQLite) ListPatients() []models.Patient {
	rows, err := s.db.Query(`SELECT id, user_id, record_no, phone, created_at FROM patients ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []models.Patient
	for rows.Next() {
		var p models.Patient
		var cat string
		if err := rows.Scan(&p.ID, &p.UserID, &p.RecordNo, &p.Phone, &cat); err != nil {
			continue
		}
		p.CreatedAt, _ = tparse(cat)
		out = append(out, p)
	}
	return out
}

func (s *SQLite) DoctorByUserID(uid string) (*models.Doctor, bool) {
	var d models.Doctor
	var cat string
	err := s.db.QueryRow(
		`SELECT id, user_id, department_id, specialty, created_at FROM doctors WHERE user_id = ?`, uid,
	).Scan(&d.ID, &d.UserID, &d.DepartmentID, &d.Specialty, &cat)
	if err != nil {
		return nil, false
	}
	d.CreatedAt, _ = tparse(cat)
	return &d, true
}

func (s *SQLite) NurseByUserID(uid string) (*models.Nurse, bool) {
	var n models.Nurse
	var cat string
	err := s.db.QueryRow(
		`SELECT id, user_id, department_id, created_at FROM nurses WHERE user_id = ?`, uid,
	).Scan(&n.ID, &n.UserID, &n.DepartmentID, &cat)
	if err != nil {
		return nil, false
	}
	n.CreatedAt, _ = tparse(cat)
	return &n, true
}

func (s *SQLite) PatientByUserID(uid string) (*models.Patient, bool) {
	var p models.Patient
	var cat string
	err := s.db.QueryRow(
		`SELECT id, user_id, record_no, phone, created_at FROM patients WHERE user_id = ?`, uid,
	).Scan(&p.ID, &p.UserID, &p.RecordNo, &p.Phone, &cat)
	if err != nil {
		return nil, false
	}
	p.CreatedAt, _ = tparse(cat)
	return &p, true
}

func (s *SQLite) DepartmentName(id string) string {
	var name string
	err := s.db.QueryRow(`SELECT name FROM departments WHERE id = ?`, id).Scan(&name)
	if err != nil {
		return id
	}
	return name
}

func (s *SQLite) DisplayNameForUser(uid string) string {
	var dn, un string
	err := s.db.QueryRow(`SELECT display_name, username FROM users WHERE id = ?`, uid).Scan(&dn, &un)
	if err != nil {
		return uid
	}
	if dn != "" {
		return dn
	}
	return un
}

func (s *SQLite) DoctorByID(id string) (*models.Doctor, bool) {
	rows, err := s.db.Query(`SELECT id, user_id, department_id, specialty, created_at FROM doctors WHERE id = ?`, id)
	if err != nil {
		return nil, false
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false
	}
	var d models.Doctor
	var cat string
	if err := rows.Scan(&d.ID, &d.UserID, &d.DepartmentID, &d.Specialty, &cat); err != nil {
		return nil, false
	}
	d.CreatedAt, _ = tparse(cat)
	return &d, true
}

func (s *SQLite) PatientByID(id string) (*models.Patient, bool) {
	var p models.Patient
	var cat string
	err := s.db.QueryRow(
		`SELECT id, user_id, record_no, phone, created_at FROM patients WHERE id = ?`, id,
	).Scan(&p.ID, &p.UserID, &p.RecordNo, &p.Phone, &cat)
	if err != nil {
		return nil, false
	}
	p.CreatedAt, _ = tparse(cat)
	return &p, true
}

func (s *SQLite) hasPatient(id string) bool {
	var n int64
	err := s.db.QueryRow(`SELECT COUNT(1) FROM patients WHERE id = ?`, id).Scan(&n)
	return err == nil && n > 0
}

func (s *SQLite) hasDoctor(id string) bool {
	var n int64
	err := s.db.QueryRow(`SELECT COUNT(1) FROM doctors WHERE id = ?`, id).Scan(&n)
	return err == nil && n > 0
}

func (s *SQLite) AddAppointment(patientID, doctorID string, when time.Time, note string) error {
	if !s.hasPatient(patientID) || !s.hasDoctor(doctorID) {
		return fmt.Errorf("patient or doctor not found")
	}
	seq, err := s.nextSeq("appt")
	if err != nil {
		return err
	}
	id := fmt.Sprintf("appt-%d", seq)
	_, err = s.db.Exec(`INSERT INTO appointments(id,patient_id,doctor_id,scheduled,note,status,created_at) VALUES(?,?,?,?,?,?,?)`,
		id, patientID, doctorID, tfmt(when), note, "scheduled", tfmt(time.Now()))
	return err
}

func (s *SQLite) ListAppointments() []models.Appointment {
	rows, err := s.db.Query(`SELECT id, patient_id, doctor_id, scheduled, note, status, created_at FROM appointments ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanAppointments(rows)
}

func (s *SQLite) scanAppointments(rows *sql.Rows) []models.Appointment {
	var out []models.Appointment
	for rows.Next() {
		var a models.Appointment
		var st, cat, sched string
		if err := rows.Scan(&a.ID, &a.PatientID, &a.DoctorID, &sched, &a.Note, &st, &cat); err != nil {
			continue
		}
		a.Status = st
		a.CreatedAt, _ = tparse(cat)
		a.Scheduled, _ = tparse(sched)
		out = append(out, a)
	}
	return out
}

func (s *SQLite) ListAppointmentsForDoctor(doctorProfileID string) []models.Appointment {
	rows, err := s.db.Query(
		`SELECT id, patient_id, doctor_id, scheduled, note, status, created_at FROM appointments WHERE doctor_id = ? ORDER BY scheduled`, doctorProfileID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanAppointments(rows)
}

func (s *SQLite) ListAppointmentsForPatient(patientProfileID string) []models.Appointment {
	rows, err := s.db.Query(
		`SELECT id, patient_id, doctor_id, scheduled, note, status, created_at FROM appointments WHERE patient_id = ? ORDER BY scheduled`, patientProfileID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanAppointments(rows)
}

func (s *SQLite) CreateVisit(patientID, doctorProfileID, deptID, complaint string) (*models.Visit, error) {
	if !s.hasPatient(patientID) || !s.hasDoctor(doctorProfileID) {
		return nil, errors.New("patient or doctor not found")
	}
	if !s.hasDept(deptID) {
		return nil, errors.New("department not found")
	}
	seq, err := s.nextSeq("visit")
	if err != nil {
		return nil, err
	}
	id := fmt.Sprintf("visit-%d", seq)
	now := time.Now()
	_, err = s.db.Exec(`INSERT INTO visits(id,patient_id,doctor_id,department_id,chief_complaint,status,started_at,closed_at,created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
		id, patientID, doctorProfileID, deptID, complaint, "open", tfmt(now), nil, tfmt(now))
	if err != nil {
		return nil, err
	}
	return &models.Visit{
		ID: id, PatientID: patientID, DoctorID: doctorProfileID, DepartmentID: deptID,
		ChiefComplaint: complaint, Status: "open", StartedAt: now, CreatedAt: now,
	}, nil
}

func (s *SQLite) ListVisits() []models.Visit {
	rows, err := s.db.Query(`SELECT id, patient_id, doctor_id, department_id, chief_complaint, status, started_at, closed_at, created_at FROM visits ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanVisits(rows)
}

func (s *SQLite) scanVisits(rows *sql.Rows) []models.Visit {
	var out []models.Visit
	for rows.Next() {
		var v models.Visit
		var sa, ca string
		var cl sql.NullString
		if err := rows.Scan(&v.ID, &v.PatientID, &v.DoctorID, &v.DepartmentID, &v.ChiefComplaint, &v.Status, &sa, &cl, &ca); err != nil {
			continue
		}
		v.StartedAt, _ = tparse(sa)
		v.CreatedAt, _ = tparse(ca)
		if cl.Valid && cl.String != "" {
			t, err := tparse(cl.String)
			if err == nil {
				v.ClosedAt = &t
			}
		}
		out = append(out, v)
	}
	return out
}

func (s *SQLite) ListVisitsForDoctor(doctorProfileID string) []models.Visit {
	rows, err := s.db.Query(
		`SELECT id, patient_id, doctor_id, department_id, chief_complaint, status, started_at, closed_at, created_at FROM visits WHERE doctor_id = ? ORDER BY started_at DESC`, doctorProfileID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanVisits(rows)
}

func (s *SQLite) ListVisitsForPatient(patientProfileID string) []models.Visit {
	rows, err := s.db.Query(
		`SELECT id, patient_id, doctor_id, department_id, chief_complaint, status, started_at, closed_at, created_at FROM visits WHERE patient_id = ? ORDER BY started_at DESC`, patientProfileID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanVisits(rows)
}

func (s *SQLite) VisitByID(id string) (*models.Visit, bool) {
	var v models.Visit
	var sa, ca string
	var cl sql.NullString
	err := s.db.QueryRow(
		`SELECT id, patient_id, doctor_id, department_id, chief_complaint, status, started_at, closed_at, created_at FROM visits WHERE id = ?`, id,
	).Scan(&v.ID, &v.PatientID, &v.DoctorID, &v.DepartmentID, &v.ChiefComplaint, &v.Status, &sa, &cl, &ca)
	if err != nil {
		return nil, false
	}
	v.StartedAt, _ = tparse(sa)
	v.CreatedAt, _ = tparse(ca)
	if cl.Valid && cl.String != "" {
		t, err := tparse(cl.String)
		if err == nil {
			v.ClosedAt = &t
		}
	}
	return &v, true
}

func (s *SQLite) hasVisit(id string) bool {
	var n int64
	err := s.db.QueryRow(`SELECT COUNT(1) FROM visits WHERE id = ?`, id).Scan(&n)
	return err == nil && n > 0
}

func (s *SQLite) AddMedicalRecord(visitID, kind, authorUserID, content string) error {
	if !s.hasVisit(visitID) {
		return errors.New("visit not found")
	}
	seq, err := s.nextSeq("emr")
	if err != nil {
		return err
	}
	id := fmt.Sprintf("emr-%d", seq)
	_, err = s.db.Exec(`INSERT INTO medical_records(id, visit_id, kind, author_user_id, content, created_at) VALUES(?,?,?,?,?,?)`,
		id, visitID, kind, authorUserID, content, tfmt(time.Now()))
	return err
}

func (s *SQLite) ListRecordsForVisit(visitID string) []models.MedicalRecord {
	rows, err := s.db.Query(`SELECT id, visit_id, kind, author_user_id, content, created_at FROM medical_records WHERE visit_id = ?`, visitID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanRecords(rows)
}

func (s *SQLite) ListRecords() []models.MedicalRecord {
	rows, err := s.db.Query(`SELECT id, visit_id, kind, author_user_id, content, created_at FROM medical_records ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanRecords(rows)
}

func (s *SQLite) scanRecords(rows *sql.Rows) []models.MedicalRecord {
	var out []models.MedicalRecord
	for rows.Next() {
		var rec models.MedicalRecord
		var cat string
		if err := rows.Scan(&rec.ID, &rec.VisitID, &rec.Kind, &rec.AuthorUserID, &rec.Content, &cat); err != nil {
			continue
		}
		rec.CreatedAt, _ = tparse(cat)
		out = append(out, rec)
	}
	return out
}

func (s *SQLite) CreateBill(visitID, patientID, title string, amountCent int64) (string, error) {
	if !s.hasVisit(visitID) || !s.hasPatient(patientID) {
		return "", errors.New("visit or patient not found")
	}
	seq, err := s.nextSeq("bill")
	if err != nil {
		return "", err
	}
	id := fmt.Sprintf("bill-%d", seq)
	_, err = s.db.Exec(`INSERT INTO bills(id, visit_id, patient_id, title, amount_cent, status, created_at, paid_at) VALUES(?,?,?,?,?,?,?,?)`,
		id, visitID, patientID, title, amountCent, "unpaid", tfmt(time.Now()), nil)
	return id, err
}

func (s *SQLite) ListBillsForPatient(patientProfileID string) []models.Bill {
	rows, err := s.db.Query(`SELECT id, visit_id, patient_id, title, amount_cent, status, created_at, paid_at FROM bills WHERE patient_id = ?`, patientProfileID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanBills(rows)
}

func (s *SQLite) ListBills() []models.Bill {
	rows, err := s.db.Query(`SELECT id, visit_id, patient_id, title, amount_cent, status, created_at, paid_at FROM bills ORDER BY id`)
	if err != nil {
		return nil
	}
	defer rows.Close()
	return s.scanBills(rows)
}

func (s *SQLite) scanBills(rows *sql.Rows) []models.Bill {
	var out []models.Bill
	for rows.Next() {
		var b models.Bill
		var cat string
		var paid sql.NullString
		if err := rows.Scan(&b.ID, &b.VisitID, &b.PatientID, &b.Title, &b.AmountCent, &b.Status, &cat, &paid); err != nil {
			continue
		}
		b.CreatedAt, _ = tparse(cat)
		if paid.Valid && paid.String != "" {
			t, err := tparse(paid.String)
			if err == nil {
				b.PaidAt = &t
			}
		}
		out = append(out, b)
	}
	return out
}

func (s *SQLite) PayBill(billID string) error {
	var status string
	err := s.db.QueryRow(`SELECT status FROM bills WHERE id = ?`, billID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("bill not found")
	}
	if err != nil {
		return err
	}
	if status == "paid" {
		return errors.New("already paid")
	}
	now := tfmt(time.Now())
	_, err = s.db.Exec(`UPDATE bills SET status = 'paid', paid_at = ? WHERE id = ?`, now, billID)
	return err
}

// Reset clears persisted data and sessions, then recreates bootstrap admin from env.
func (s *SQLite) Reset() {
	_, _ = s.db.Exec(`DELETE FROM sessions`)
	_, _ = s.db.Exec(`DELETE FROM medical_records`)
	_, _ = s.db.Exec(`DELETE FROM bills`)
	_, _ = s.db.Exec(`DELETE FROM visits`)
	_, _ = s.db.Exec(`DELETE FROM appointments`)
	_, _ = s.db.Exec(`DELETE FROM doctors`)
	_, _ = s.db.Exec(`DELETE FROM nurses`)
	_, _ = s.db.Exec(`DELETE FROM patients`)
	_, _ = s.db.Exec(`DELETE FROM departments`)
	_, _ = s.db.Exec(`DELETE FROM users`)
	for _, k := range []string{"user", "dept", "doc", "nurse", "pat", "appt", "visit", "emr", "bill"} {
		_, _ = s.db.Exec(`UPDATE meta SET v = 0 WHERE k = ?`, k)
	}
	_ = s.bootstrapAdminTx()
}

var _ Store = (*SQLite)(nil)
