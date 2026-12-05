# School Management System

Website and Student Management System for **Ashuganj Tap Bidyut Kendra High School**
(আশুগঞ্জ তাপ বিদ্যুৎ কেন্দ্র উচ্চ বিদ্যালয়, Ashuganj, Brahmanbaria, estd. 1972).
Made for Web Technology Project 250.

> Student project, not the official school website. Every student, teacher, mark and phone
> number in the demo data is made up.

## Tech Stack

- **Backend:** Go, Gin, PostgreSQL, pgx, golang-migrate, JWT + bcrypt
- **Frontend:** React, Vite, React Router, Axios

## Prerequisites

- Go 1.21+
- PostgreSQL (16 or newer)
- Node.js 18+ and npm
- golang-migrate CLI (or run the `.up.sql` files with `psql`, see below)

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/JubMatrix/school-managment-system.git
cd school-managment-system
```

### 2. Set up the database

Create a PostgreSQL database named `school_management`.

### 3. Configure environment variables

```bash
cp backend/.env.example backend/.env
# Edit backend/.env with your database password and a strong JWT secret
```

### 4. Run migrations, the admin user and the demo data

```bash
cd backend
migrate -path migrations -database "postgres://postgres:YOUR_PASSWORD@localhost:5432/school_management?sslmode=disable" up
psql -U postgres -h localhost -d school_management -f migrations/seed.sql
psql -U postgres -h localhost -d school_management -f migrations/demo_seed.sql
```

Without the migrate CLI, run the two `.up.sql` files in order instead:

```bash
psql -U postgres -h localhost -d school_management -f migrations/000001_init_schema.up.sql
psql -U postgres -h localhost -d school_management -f migrations/000002_school_portal.up.sql
```

`demo_seed.sql` is optional. It adds classes 3 to 10 (sections A and B), 10 teachers, 80 students,
two exams with full marksheets, 10 days of attendance, fees and notices. Running it twice is safe.

### 5. Build the website and start the server

```bash
cd frontend
npm install
npm run build
cd ../backend
go run cmd/server/main.go
```

Open **http://localhost:8080**. The Go server serves the API under `/api/v1` and the built React app
from `frontend/dist`.

While working on the frontend, run `npm run dev` in `frontend` instead and open http://localhost:5173.
Vite sends the `/api` calls to the Go server on port 8080.

## Logins (demo data)

| Who | Login | Password |
|---|---|---|
| Admin | `admin@school.com` | `Admin@123456` |
| Teacher | e.g. `shahidul.islam@atpshs.example` (Mathematics) | `Teacher@123` |
| Student | roll number, e.g. `090201` (the first zero can be left out) | the roll number, e.g. `090201` |

Students can change their password after logging in (at least 8 characters).

### Roll number format

Class code + section code + roll in the section: `090201` = class 9, section B (02), roll 1.

## What's on the website

**Home page** (`/`)
- Notice ticker, hero with the school photo and live numbers (students, teachers, pass rate)
- About, headmaster's message, Academics (classes 3–10, subjects, grading table)
- **Check result** by roll number (marksheets of every exam, GPA and class position)
- Notice board with category filter, teachers, admission steps + enquiry form, contact form
- Visitor counter in the footer (each browser is counted once a day)

**Student portal** (`/portal`)
- Overview: latest GPA, class position, attendance, fees due, own details, GPA progress, notices
- Marksheets of every exam (printable), attendance by day, fees, notices, change password

**Student Management System** (`/admin`, admin and teachers)
- Overview: students, average GPA, pass rate, attendance, fees due, GPA by class, grade
  distribution, attendance of the last days, blood groups, top students, recent notices
- Students: filter by class, search by name, roll, email, father's name or blood group; profile with
  details, marksheets, attendance and fees; add, edit, delete; enter marks (grades update while typing)
- Exams & results: create exams, ranked class result sheet, enter the marks of a whole class at once
- Attendance: daily roll call per class and a class report
- Fees (admin): add a fee for one student or a whole class, mark paid / unpaid
- Notices, Inbox (admission enquiries and contact messages), Classes, subjects and teachers

Teachers only see the classes they teach and can only enter marks for their own subjects.

## Grading (Bangladesh system)

| Marks | 80–100 | 70–79 | 60–69 | 50–59 | 40–49 | 33–39 | 0–32 |
|---|---|---|---|---|---|---|---|
| Grade | A+ | A | A- | B | C | D | F |
| Point | 5.00 | 4.00 | 3.50 | 3.00 | 2.00 | 1.00 | 0.00 |

GPA is the average of the subject points. One F in any subject makes the GPA 0.00.
Class position is ranked by GPA, then by total marks.

## Environment Variables

| Variable | Description | Default |
|---|---|---|
| `APP_PORT` | Server port | `8080` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `postgres` |
| `DB_PASSWORD` | Database password | — |
| `DB_NAME` | Database name | `school_management` |
| `JWT_SECRET` | Secret key for signing JWTs | — |
| `JWT_EXPIRY_HOURS` | Token lifetime in hours | `24` |
| `CORS_ORIGINS` | Comma separated origins allowed to call the API | `http://localhost:5173` |
| `STATIC_DIR` | Folder of the built React app | `../frontend/dist` |

## Roles

| Role | Permissions |
|---|---|
| Admin | Full access: users, classes, subjects, students, teachers, exams, marks, fees, notices, inbox |
| Teacher | Own classes and students, attendance, marks of own subjects, post notices |
| Student | Own profile, results, attendance, fees and notices (read-only), change password |

## API

All routes start with `/api/v1`. Responses are `{ "data": ..., "message": "..." }` or `{ "error": "..." }`.

| Method | URL | Who |
|---|---|---|
| GET | `/health` | anyone |
| GET | `/public/overview`, `/public/teachers`, `/public/notices?category=` | anyone |
| GET | `/public/results/:roll` | anyone (marks only, no private details) |
| POST | `/public/visit`, `/public/admissions`, `/public/messages` | anyone |
| POST | `/auth/login` (email), `/auth/student-login` (roll number) | anyone |
| GET / PUT | `/auth/me`, `/auth/change-password` | logged in |
| GET | `/dashboard` | logged in (shape depends on the role) |
| CRUD | `/classes`, `/subjects`, `/teachers`, `/students` | admin (teachers read their own) |
| GET | `/students/me` | student |
| POST / GET | `/attendance/mark`, `/attendance`, `/attendance/me`, `/attendance/reports/...` | admin, teacher, student (own) |
| GET / POST / PUT / DELETE | `/exams`, `/exams/:id` | admin (everyone can list) |
| PUT | `/exams/:id/marks` | admin, teacher (own subjects) |
| GET | `/exams/:id/results` | admin, teacher (class result sheet) |
| GET | `/results/me`, `/results/student/:studentId` | student (own), admin, teacher |
| GET / POST / PUT / PATCH / DELETE | `/fees`, `/fees/class`, `/fees/:id`, `/fees/:id/status`, `/fees/student/:id` | admin |
| GET | `/fees/me` | student |
| GET / POST / PUT / DELETE | `/notices`, `/notices/:id` | everyone reads, admin and teachers post |
| GET / DELETE | `/inbox/admissions`, `/inbox/messages` | admin |

## Tests

```bash
cd backend
go test ./...
```

## Project Structure

```
school-managment-system/
├── PLAN.md
├── README.md
├── backend/
│   ├── cmd/server/main.go        routes and wiring
│   ├── internal/
│   │   ├── config/               .env loader
│   │   ├── database/             pgx pool
│   │   ├── handlers/             HTTP handlers (+ serving the React build)
│   │   ├── middleware/           JWT, roles, rate limit, body limit
│   │   ├── models/
│   │   ├── repository/           SQL
│   │   ├── services/             business logic (grading, GPA, positions, fees…)
│   │   └── utils/
│   ├── migrations/               000001 schema, 000002 school portal, seed.sql, demo_seed.sql
│   ├── .env.example
│   └── go.mod
└── frontend/
    ├── public/images/            logo.png, school.png, favicon.png
    └── src/
        ├── pages/Home.jsx        home page
        ├── pages/Login.jsx       student / teacher login
        ├── pages/Portal.jsx      student portal
        ├── pages/admin/          Student Management System
        ├── components/           marksheet, modal, charts, icons
        └── styles/               base.css, site.css (home + login), app.css (portal + dashboard)
```

To change the pictures, replace `frontend/public/images/logo.png` or `school.png` (keep the names)
and build again.

## License

This project is for educational purposes (Web Technology Project 250).
