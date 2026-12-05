# School Management System

A full-stack school management system built with Go (Gin) and React (Vite).

## Tech Stack

- **Backend:** Go, Gin, PostgreSQL 18, pgx, golang-migrate, JWT + bcrypt
- **Frontend:** React, Vite, React Router, Axios

## Prerequisites

- Go 1.21+
- PostgreSQL 18
- Node.js 18+ and npm
- golang-migrate CLI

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
# Edit backend/.env with your database credentials and a strong JWT secret
```

### 4. Run migrations and seed admin user

```bash
cd backend
migrate -path migrations -database "postgres://postgres:YOUR_PASSWORD@localhost:5432/school_management?sslmode=disable" up
psql -U postgres -h localhost -p 5432 -d school_management -f migrations/seed.sql
```

### 5. Start the backend

```bash
cd backend
go run cmd/server/main.go
```

The API server starts on `http://localhost:8080`.

### 6. Health check

```
GET http://localhost:8080/api/v1/health
```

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

## Roles

| Role | Permissions |
|---|---|
| Admin | Full access: manage users, classes, subjects, students, teachers, fees, notices |
| Teacher | View own classes/students, mark attendance, enter marks, post notices |
| Student | View own profile, attendance, results, fees, and notices (read-only) |

## Project Structure

```
school-managment-system/
├── PLAN.md
├── README.md
├── .gitignore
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
│   ├── migrations/
│   ├── .env.example
│   └── go.mod
└── frontend/
    └── (React + Vite app)
```

## License

This project is for educational purposes (Web Technology Project 250).
