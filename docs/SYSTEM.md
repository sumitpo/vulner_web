# Hospital information platform (demo) — system overview

This repo is a **Go + SQLite (default) or in-memory** teaching/lab demo: **RBAC**, multi-role UIs, **zerolog** colored console plus **JSON file** logging, and **Ruby + Faker** data seeding via the Seed API (no hard-coded business data in Go).

---

## 1. Run

```bash
export HOSPITAL_BOOTSTRAP_USER=admin
export HOSPITAL_BOOTSTRAP_PASSWORD=ChangeMe123
export HOSPITAL_SEED_KEY=dev-seed-secret   # seed API only
go run ./cmd/hospital
```

- **Configuration (Viper)**: precedence **CLI flags > environment > config file > defaults**. Default search: `./hospital.{yaml,yml,json,toml}`, `./config/hospital.*`, or set **`HOSPITAL_CONFIG`** / `-c` / `--config`. If those are missing, the app falls back to **`./hospital.example.yaml`** (or `.yml`, or under `config/`) so the shipped example applies. If both `hospital.yaml` and `hospital.example.yaml` exist, **`hospital.yaml` wins**. Keys: `addr`, `bootstrap_user`, `bootstrap_password`, `seed_key`, `db`, `store`, `log_level`, `log_file`, `log_color`. See repo root `hospital.example.yaml`.
- **HOSPITAL_STORE**: unset or anything other than `memory` → **SQLite** at `HOSPITAL_DB` (default `data/hospital.db`). Set to `memory` for a volatile in-process store (sessions not persisted).
- **HOSPITAL_DB**: SQLite file path when using the default store.
- **ADDR**: HTTP listen address, default `:8080`.
- **LOG_FILE / LOG_LEVEL / LOG_COLOR**: see `internal/logging/logging.go`.
- **HOSPITAL_BOOTSTRAP_USER / PASSWORD**: on first start, if no user with that name exists, create an **admin** (restarts do not reset the password).
- **HOSPITAL_SEED_KEY**: if unset, all `/api/v1/seed/*` return 403; when set, requests must send **`X-Seed-Key` with the same value**.

---

## 2. Roles

| Role | Typical duties | Main URL |
|------|----------------|----------|
| **admin** | Departments, create doctor/nurse/patient accounts and profiles | `/app/admin` |
| **doctor** | Appointments, open visits, physician EMR, demo billing | `/app/doctor` |
| **nurse** | Visit list, nursing notes | `/app/nurse` |
| **patient** | Self-booking, visit summary, **mock pay** unpaid bills | `/app/patient` |

---

## 3. Subsystems (summary)

### 3.1 Administration (admin)

- Departments: add + list (current scope).
- Create **doctor / nurse / patient** logins and attach **doctor/nurse/patient** profiles as needed.
- **Only admin** may access `/app/admin/*`.

### 3.2 Outpatient / EMR (doctor + nurse)

- **Visit**: opened by a doctor; demo flow auto-attaches an “Outpatient consultation” style bill.
- **MedicalRecord**:
  - `kind=doctor`: doctor handlers only.
  - `kind=nurse`: nurse handlers only.
- Nurse UI lists **all visits** for demo convenience; production should scope by unit/ward.

### 3.3 Appointments (patient + doctor views)

- Patients book at `/app/patient` (doctor + time).
- Doctors see appointments bound to their **doctor profile ID**.

### 3.4 Billing (patient)

- **Bill** ties **Visit** to **Patient**; patients may only pay **their own** bills (server checks `bill_id`).

---

## 4. Data model and persistence

- **SQLite (default)** at `HOSPITAL_DB` (`data/hospital.db` if unset): survives restarts; **sessions** are stored in SQLite, so logins remain valid across process restarts until expiry or logout.
- **`HOSPITAL_STORE=memory`**: in-process only; cleared on restart (sessions lost).
- **No baked-in** departments/users: use **`scripts/seed_faker.rb`**, admin UI, or `/api/v1/seed/*`.
- **POST `/api/v1/seed/reset`**: wipes domain tables (and sessions when using SQLite) and re-runs bootstrap admin from `HOSPITAL_BOOTSTRAP_*`.

---

## 5. Seed HTTP API (requires `X-Seed-Key`)

| Method | Path | Notes |
|--------|------|-------|
| POST | `/api/v1/seed/department` | `{"name":"Internal Medicine"}` → `{"id":"dept-1"}` |
| POST | `/api/v1/seed/user` | `username`, `password`, `role`, `display_name` |
| POST | `/api/v1/seed/doctor` | `user_id`, `department_id`, `specialty` |
| POST | `/api/v1/seed/nurse` | `user_id`, `department_id` |
| POST | `/api/v1/seed/patient` | `user_id`, `phone`, `record_no` (optional) |
| POST | `/api/v1/seed/appointment` | `patient_id`, `doctor_id`, `scheduled` RFC3339 |
| POST | `/api/v1/seed/visit` | opens a visit and a demo bill |
| POST | `/api/v1/seed/reset` | reset (+ bootstrap admin) |

Public read-only: `GET /api/v1/departments`, `GET /api/v1/doctors`, `GET /api/v1/nurses` (demo directory for guests; production should filter PII).

---

## 6. Ruby + Faker seeding

Requires **Ruby 2.7+** (Faker 3.x). Use a current Ruby via Homebrew, rbenv, or asdf if the OS ships Ruby 2.6.

```bash
cd scripts
bundle install
export HOSPITAL_SEED_KEY=dev-seed-secret
export HOSPITAL_BASE=http://127.0.0.1:8080
bundle exec ruby seed_faker.rb
```

Optional reset → departments → bulk users/profiles → appointments and visits. Default password rules are set in the script (`HOSPITAL_DEMO_PASSWORD` optional).

---

## 7. Logging

- **stderr**: `zerolog` `ConsoleWriter`, colored human-readable.
- **File**: default `logs/app.log` (**JSON lines**, same fields as console).

---

## 8. Safety and scope

- For **your own lab / authorized ranges only**; do not test systems without permission.
- Demo omits CSRF tokens, rate limits, durable audit, forced HTTPS, and other production controls—harden before exposure.
