# School Management System

Website and Student Management System for **Ashuganj Tap Bidyut Kendra High School**
(আশুগঞ্জ তাপ বিদ্যুৎ কেন্দ্র উচ্চ বিদ্যালয়, Ashuganj, Brahmanbaria, estd. 1972).
Made for Web Technology Project 250.

> Student project, not the official school website. Every student, teacher, mark and phone
> number in the demo data is made up.

## Tech Stack

- **Backend:** Go, Gin, SQLite (`modernc.org/sqlite`, pure Go, no C compiler needed), JWT + bcrypt
- **Frontend:** React, Vite, React Router, Axios

## Prerequisites

- Go 1.21+
- Node.js 18+ and npm

Nothing else. There is no database server to install: the whole database is one file.

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/JubMatrix/school-managment-system.git
cd school-managment-system
```

### 2. The database

The database is the file `backend/data/school.db`. It is made automatically the first time the
server starts:

- `database/schema.sql` creates the tables (it runs on every start and never touches existing data)
- `database/seed.sql` loads the admin user and the demo data, only when the database is empty

The demo data has classes 3 to 10 (sections A and B), 10 teachers, 110 subjects, 80 students
(10 per class), two exams with full marksheets, 10 school days of attendance, fees, notices and a few
inbox messages.

To start again with fresh demo data, stop the server and delete the `backend/data` folder.

### 3. Environment variables (optional)

```bash
cp backend/.env.example backend/.env
```

Everything has a default, so this step can be skipped. Without `JWT_SECRET` a random secret is made
once and saved in `backend/data/jwt_secret`.

### 4. Check the build (optional)

```bash
cd backend
go vet ./...
go test ./...
cd ..
```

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
| `DATABASE_PATH` | SQLite database file | `data/school.db` |
| `SQL_DIR` | Folder with `schema.sql` and `seed.sql` | `../database` |
| `JWT_SECRET` | Secret key for signing JWTs | random, saved in `data/jwt_secret` |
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
├── database/
│   ├── schema.sql                all tables
│   └── seed.sql                  admin + demo data for classes 3 to 10
├── backend/
│   ├── cmd/server/main.go        routes and wiring
│   ├── internal/
│   │   ├── config/               .env loader
│   │   ├── database/             opens SQLite, runs schema.sql and seed.sql
│   │   ├── handlers/             HTTP handlers (+ serving the React build)
│   │   ├── middleware/           JWT, roles, rate limit, body limit
│   │   ├── models/
│   │   ├── repository/           SQL
│   │   ├── services/             business logic (grading, GPA, positions, fees…)
│   │   └── utils/
│   ├── data/                     school.db (made on the first run, not in git)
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
