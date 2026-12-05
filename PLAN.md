# School Management System: Project Plan

Course: Web Technology Project 250
Goal: A working, well-structured school management system built fast, without cutting quality.

> **Instructions for the AI agent:** Read this whole file before writing any code. Follow the stack, structure, conventions and build order below. Build one phase at a time, run and test it, and stop for review at the end of each phase. Do not add features outside this plan without asking.

---

## 1. Tech Stack (fixed)

| Layer | Choice |
|---|---|
| Backend | **Go** (latest stable), **Gin** router |
| Database | **SQLite**, one file `backend/data/school.db` (`modernc.org/sqlite`, pure Go) |
| DB access | `database/sql`, plain SQL, no heavy ORM |
| Schema + seed | `database/schema.sql` and `database/seed.sql`, run automatically on the first start |
| Auth | JWT (access token) + bcrypt password hashing |
| Config | `.env` file, loaded at startup (never committed) |
| Frontend | **React + Vite**, React Router, Axios |
| API testing | Postman + Go tests |

---

## 2. Roles and Permissions

| Role | Can do |
|---|---|
| **Admin** | Everything: manage users, classes, subjects, students, teachers, fees, notices |
| **Teacher** | View own classes and students, mark attendance, enter marks, post notices |
| **Student** | View own profile, attendance, results, fees and notices (read-only) |

Permissions are enforced in the backend by middleware. The frontend only hides UI; it is never the security layer.

---

## 3. MVP Scope (modules)

1. **Auth**: register (admin creates users), login, `/me`, change password
2. **Classes & Sections**: CRUD
3. **Subjects**: CRUD, assigned to a class and a teacher
4. **Students**: CRUD, linked to a user and a class, search and pagination
5. **Teachers**: CRUD, linked to a user
6. **Attendance**: teacher marks daily attendance per class; reports per student and per class
7. **Exams & Marks**: create exams, enter marks per subject, auto-calculate total, percentage and grade
8. **Fees**: admin creates fee records per student, marks paid/unpaid
9. **Notices**: admin/teacher posts, everyone reads
10. **Dashboards**: role-based summary counts

Out of scope for now: parent portal, timetable, online payments, email/SMS, file uploads.

Stretch (only after every MVP phase is built and tested, in this order): timetable, PDF report cards, CSV import of students, refresh tokens, parent portal.

---

## 4. Database Schema (starting point)

All tables have `id` (primary key), `created_at`, `updated_at`. Use foreign keys, `NOT NULL` where sensible, and indexes on foreign keys.

- `users` (name, email UNIQUE, password_hash, role: admin|teacher|student, is_active)
- `classes` (name, section) UNIQUE(name, section)
- `teachers` (user_id UNIQUE, phone, qualification)
- `students` (user_id UNIQUE, roll_no, class_id, guardian_name, guardian_phone, date_of_birth, address) UNIQUE(class_id, roll_no)
- `subjects` (name, class_id, teacher_id) 
- `attendance` (student_id, class_id, date, status: present|absent|late, marked_by) UNIQUE(student_id, date)
- `exams` (name, class_id, exam_date)
- `marks` (exam_id, student_id, subject_id, marks_obtained, total_marks) UNIQUE(exam_id, student_id, subject_id)
- `fees` (student_id, title, amount, due_date, status: paid|unpaid, paid_at)
- `notices` (title, body, audience: all|teachers|students, created_by)

Grade scale (Bangladesh GPA system): 80+ = A+ (5.00), 70+ = A (4.00), 60+ = A- (3.50), 50+ = B (3.00), 40+ = C (2.00), 33+ = D (1.00), below 33 = F (0.00). One F makes the GPA 0.00.

---

## 5. Project Structure

```
school-management-system/
├── PLAN.md
├── README.md
├── .gitignore
├── docs/                    (ERD image, Postman collection)
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/
│   │   ├── config/
│   │   ├── database/
│   │   ├── handlers/
│   │   ├── middleware/
│   │   ├── models/
│   │   ├── repository/
│   │   ├── services/
│   │   └── utils/
│   ├── data/            (school.db, made on first run)
│   ├── .env.example
│   └── go.mod
└── frontend/
    └── (React + Vite app)
```

Flow: **handler -> service -> repository -> database**. Handlers never contain SQL.

---

## 6. Conventions

**API**
- Base path `/api/v1`, JSON only
- Standard success response: `{ "data": ..., "message": "..." }`
- Standard error response: `{ "error": "readable message" }` with the correct HTTP status (400, 401, 403, 404, 409, 500)
- Lists support `?page=1&limit=10&search=...`
- Validate all input; never trust the client

**Code quality**
- Run `gofmt` and `go vet` before every commit
- Handle every error; no ignored errors; no panics for normal failures
- Use parameterized SQL only (no string-built queries)
- No secrets in code; use `.env`
- Small, focused functions with clear names; comments only where logic is not obvious
- Never return `password_hash` in any response
- Add rate limiting on the login endpoint, a request body size limit, and a CORS allow-list (frontend origin only)
- Never log passwords, tokens or other secrets
- Multi-step writes (e.g. creating a student and its user account) run in a single database transaction

**Git**
- Commit after each working module with a clear message (`feat: add attendance module`)
- Branch `main` always runs

---

## 7. Build Order

Complete each phase fully (code + manual test) before moving to the next.

- [x] **Phase 0: Repo setup**: folders, `git init`, `.gitignore` (include `.env`, `node_modules`), `.env.example`, README stub
- [x] **Phase 1: Backend skeleton**: `go mod init`, config loader, database connection, Gin server, `GET /api/v1/health`, graceful shutdown, CORS for the frontend
- [x] **Phase 2: Migrations**: all tables from section 4, up and down files, a seed script with one admin user
- [x] **Phase 3: Auth**: login, JWT middleware, role middleware, `/me`, change password
- [x] **Phase 4: Classes, Subjects, Teachers, Students**: full CRUD with validation, pagination and search
- [x] **Phase 5: Attendance**: mark (bulk per class per date), view, per-student and per-class reports
- [x] **Phase 6: Exams & Marks**: create exams, enter marks, result calculation (total, percentage, grade), result sheet per student and per class
- [x] **Phase 7: Fees and Notices**
- [x] **Phase 8: Dashboard endpoints**: counts per role
- [ ] **Phase 9: Backend tests**: unit tests for auth, grade calculation and key handlers; fix bugs
- [x] **Phase 10: Frontend**: login, protected routes, role-based layouts, then pages for each module
- [x] **Phase 11: Polish**: loading and error states, form validation messages, seed demo data, responsive layout check
- [ ] **Phase 12: Docs and delivery**: README (setup, env vars, run steps, API list, ERD image), Dockerfile (optional), final end-to-end test of every role

---

## 8. Definition of Done (per phase)

- Code compiles and the server starts with no errors
- Every new endpoint tested manually (Postman) for success and failure cases
- Role permissions verified (wrong role gets 403, missing or invalid token gets 401)
- A teacher can only touch their own classes and subjects; a student can only read their own data
- Business logic (grade calculation, attendance percentage, fee status) has unit tests
- `gofmt` and `go vet` clean
- Committed to Git

---

## 9. Rules for the Agent

1. Follow this plan. If something is unclear or should change, propose the change and wait for approval before doing it.
2. Work on one phase at a time, in order. Do not start the next phase until the current one meets the Definition of Done.
3. After each phase, run the server and the tests, then report what was built, what was tested and what passed or failed.
4. Never claim something works unless it was actually run. Say plainly what is incomplete.
5. Do not add features, libraries or files that are not needed by the current phase.
6. Keep `.env.example`, the README and this progress list up to date as you go (tick the phase boxes in section 7).

---

## 10. Environment Variables (`backend/.env.example`)

```
APP_PORT=8080
DATABASE_PATH=data/school.db
SQL_DIR=../database
JWT_SECRET=
JWT_EXPIRY_HOURS=24
```
