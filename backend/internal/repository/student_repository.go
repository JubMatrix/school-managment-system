package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/JubMatrix/school-managment-system/backend/internal/database"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

var (
	ErrStudentNotFound = errors.New("student not found")
	ErrRollNoExists    = errors.New("roll number already exists in this class")
	ErrStudentInUse    = errors.New("cannot delete student referenced by existing records")
)

// StudentCreateInput holds validated persistence fields for creating a student.
type StudentCreateInput struct {
	Name          string
	Email         string
	PasswordHash  string
	RollNo        string
	ClassID       int64
	GuardianName  string
	GuardianPhone string
	FatherName    string
	MotherName    string
	Gender        string
	Religion      string
	BloodGroup    string
	DateOfBirth   *time.Time
	Address       string
}

// StudentUpdateInput holds validated persistence fields for updating a student.
type StudentUpdateInput struct {
	Name          string
	Email         string
	IsActive      *bool
	RollNo        string
	ClassID       int64
	GuardianName  string
	GuardianPhone string
	FatherName    string
	MotherName    string
	Gender        string
	Religion      string
	BloodGroup    string
	DateOfBirth   *time.Time
	Address       string
}

// StudentRepository defines persistence operations for students.
type StudentRepository interface {
	Create(ctx context.Context, input StudentCreateInput) (*models.Student, error)
	GetByID(ctx context.Context, id int64) (*models.Student, error)
	GetByUserID(ctx context.Context, userID int64) (*models.Student, error)
	List(ctx context.Context, p utils.Pagination, classID int64) ([]models.Student, int64, error)
	ListByTeacherUserID(ctx context.Context, teacherUserID int64, p utils.Pagination, classID int64) ([]models.Student, int64, error)
	Update(ctx context.Context, id int64, input StudentUpdateInput) (*models.Student, error)
	Delete(ctx context.Context, id int64) error
	ListByRollNo(ctx context.Context, rollNo string) ([]models.Student, error)
}

type pgStudentRepository struct {
	pool *database.DB
}

// NewStudentRepository returns a PostgreSQL-backed StudentRepository.
func NewStudentRepository(pool *database.DB) StudentRepository {
	return &pgStudentRepository{pool: pool}
}

func (r *pgStudentRepository) Create(ctx context.Context, input StudentCreateInput) (*models.Student, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin student create tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertUser = `
		INSERT INTO users (name, email, password_hash, role, is_active)
		VALUES ($1, $2, $3, 'student', true)
		RETURNING id
	`
	var userID int64
	if err := tx.QueryRow(ctx, insertUser, input.Name, input.Email, input.PasswordHash).Scan(&userID); err != nil {
		if code, _ := pgErrorCode(err); code == "23505" {
			return nil, ErrEmailExists
		}
		return nil, fmt.Errorf("insert student user: %w", err)
	}

	const insertStudent = `
		INSERT INTO students (user_id, roll_no, class_id, guardian_name, guardian_phone, date_of_birth, address,
		                      father_name, mother_name, gender, religion, blood_group)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, ''), $11, NULLIF($12, ''))
		RETURNING id
	`
	var studentID int64
	if err := tx.QueryRow(
		ctx,
		insertStudent,
		userID,
		input.RollNo,
		input.ClassID,
		input.GuardianName,
		input.GuardianPhone,
		input.DateOfBirth,
		input.Address,
		input.FatherName,
		input.MotherName,
		input.Gender,
		input.Religion,
		input.BloodGroup,
	).Scan(&studentID); err != nil {
		code, _ := pgErrorCode(err)
		switch code {
		case "23505":
			return nil, ErrRollNoExists
		case "23503":
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("insert student profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit student create tx: %w", err)
	}
	return r.GetByID(ctx, studentID)
}

func (r *pgStudentRepository) GetByID(ctx context.Context, id int64) (*models.Student, error) {
	return r.getOne(ctx, `WHERE st.id = $1`, id)
}

func (r *pgStudentRepository) GetByUserID(ctx context.Context, userID int64) (*models.Student, error) {
	return r.getOne(ctx, `WHERE st.user_id = $1`, userID)
}

func (r *pgStudentRepository) getOne(ctx context.Context, whereClause string, arg any) (*models.Student, error) {
	query := `
		SELECT st.id, st.user_id, u.name, u.email, u.is_active,
		       st.roll_no, st.class_id, c.name, c.section,
		       COALESCE(st.guardian_name, ''), COALESCE(st.guardian_phone, ''),
		       COALESCE(st.father_name, ''), COALESCE(st.mother_name, ''), COALESCE(st.gender, ''),
		       COALESCE(st.religion, ''), COALESCE(st.blood_group, ''),
		       st.date_of_birth, COALESCE(st.address, ''),
		       st.created_at, st.updated_at
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = st.class_id
	` + whereClause

	var st models.Student
	var dob *time.Time
	err := r.pool.QueryRow(ctx, query, arg).Scan(
		&st.ID, &st.UserID, &st.Name, &st.Email, &st.IsActive,
		&st.RollNo, &st.ClassID, &st.ClassName, &st.ClassSection,
		&st.GuardianName, &st.GuardianPhone,
		&st.FatherName, &st.MotherName, &st.Gender, &st.Religion, &st.BloodGroup,
		&dob, &st.Address,
		&st.CreatedAt, &st.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, fmt.Errorf("get student: %w", err)
	}
	if dob != nil {
		formatted := dob.Format("2006-01-02")
		st.DateOfBirth = &formatted
	}
	return &st, nil
}

func (r *pgStudentRepository) List(ctx context.Context, p utils.Pagination, classID int64) ([]models.Student, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = st.class_id
		WHERE ($1 = 0 OR st.class_id = $1)
		  AND ($2 = '' OR u.name ILIKE $3 OR u.email ILIKE $3 OR st.roll_no ILIKE $3 OR st.father_name ILIKE $3 OR st.blood_group ILIKE $3)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, classID, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count students: %w", err)
	}

	const listQuery = `
		SELECT st.id, st.user_id, u.name, u.email, u.is_active,
		       st.roll_no, st.class_id, c.name, c.section,
		       COALESCE(st.guardian_name, ''), COALESCE(st.guardian_phone, ''),
		       COALESCE(st.father_name, ''), COALESCE(st.mother_name, ''), COALESCE(st.gender, ''),
		       COALESCE(st.religion, ''), COALESCE(st.blood_group, ''),
		       st.date_of_birth, COALESCE(st.address, ''),
		       st.created_at, st.updated_at
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = st.class_id
		WHERE ($1 = 0 OR st.class_id = $1)
		  AND ($2 = '' OR u.name ILIKE $3 OR u.email ILIKE $3 OR st.roll_no ILIKE $3 OR st.father_name ILIKE $3 OR st.blood_group ILIKE $3)
		ORDER BY st.class_id ASC, st.roll_no ASC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.pool.Query(ctx, listQuery, classID, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list students: %w", err)
	}
	defer rows.Close()

	return scanStudents(rows, total)
}

func (r *pgStudentRepository) ListByTeacherUserID(ctx context.Context, teacherUserID int64, p utils.Pagination, classID int64) ([]models.Student, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(DISTINCT st.id)
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = st.class_id
		INNER JOIN subjects sub ON sub.class_id = st.class_id
		INNER JOIN teachers t ON t.id = sub.teacher_id
		WHERE t.user_id = $1
		  AND ($2 = 0 OR st.class_id = $2)
		  AND ($3 = '' OR u.name ILIKE $4 OR u.email ILIKE $4 OR st.roll_no ILIKE $4 OR st.father_name ILIKE $4 OR st.blood_group ILIKE $4)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, teacherUserID, classID, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count teacher students: %w", err)
	}

	const listQuery = `
		SELECT DISTINCT st.id, st.user_id, u.name, u.email, u.is_active,
		       st.roll_no, st.class_id, c.name, c.section,
		       COALESCE(st.guardian_name, ''), COALESCE(st.guardian_phone, ''),
		       COALESCE(st.father_name, ''), COALESCE(st.mother_name, ''), COALESCE(st.gender, ''),
		       COALESCE(st.religion, ''), COALESCE(st.blood_group, ''),
		       st.date_of_birth, COALESCE(st.address, ''),
		       st.created_at, st.updated_at
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = st.class_id
		INNER JOIN subjects sub ON sub.class_id = st.class_id
		INNER JOIN teachers t ON t.id = sub.teacher_id
		WHERE t.user_id = $1
		  AND ($2 = 0 OR st.class_id = $2)
		  AND ($3 = '' OR u.name ILIKE $4 OR u.email ILIKE $4 OR st.roll_no ILIKE $4 OR st.father_name ILIKE $4 OR st.blood_group ILIKE $4)
		ORDER BY st.class_id ASC, st.roll_no ASC
		LIMIT $5 OFFSET $6
	`
	rows, err := r.pool.Query(ctx, listQuery, teacherUserID, classID, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list teacher students: %w", err)
	}
	defer rows.Close()

	return scanStudents(rows, total)
}

func (r *pgStudentRepository) Update(ctx context.Context, id int64, input StudentUpdateInput) (*models.Student, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin student update tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID int64
	var currentActive bool
	err = tx.QueryRow(ctx, `
		SELECT st.user_id, u.is_active
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		WHERE st.id = $1
	`, id).Scan(&userID, &currentActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrStudentNotFound
		}
		return nil, fmt.Errorf("lookup student for update: %w", err)
	}

	activeVal := currentActive
	if input.IsActive != nil {
		activeVal = *input.IsActive
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users
		SET name = $1, email = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
	`, input.Name, input.Email, activeVal, userID); err != nil {
		if code, _ := pgErrorCode(err); code == "23505" {
			return nil, ErrEmailExists
		}
		return nil, fmt.Errorf("update student user: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE students
		SET roll_no = $1, class_id = $2, guardian_name = $3, guardian_phone = $4,
		    date_of_birth = $5, address = $6, father_name = $7, mother_name = $8,
		    gender = NULLIF($9, ''), religion = $10, blood_group = NULLIF($11, ''), updated_at = NOW()
		WHERE id = $12
	`, input.RollNo, input.ClassID, input.GuardianName, input.GuardianPhone, input.DateOfBirth, input.Address,
		input.FatherName, input.MotherName, input.Gender, input.Religion, input.BloodGroup, id); err != nil {
		code, _ := pgErrorCode(err)
		switch code {
		case "23505":
			return nil, ErrRollNoExists
		case "23503":
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("update student profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit student update tx: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *pgStudentRepository) Delete(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin student delete tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID int64
	if err := tx.QueryRow(ctx, `SELECT user_id FROM students WHERE id = $1`, id).Scan(&userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrStudentNotFound
		}
		return fmt.Errorf("lookup student for delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM students WHERE id = $1`, id); err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return ErrStudentInUse
		}
		return fmt.Errorf("delete student profile: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID); err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return ErrStudentInUse
		}
		return fmt.Errorf("delete student user: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit student delete tx: %w", err)
	}
	return nil
}

func scanStudents(rows *sql.Rows, total int64) ([]models.Student, int64, error) {
	var items []models.Student
	for rows.Next() {
		var st models.Student
		var dob *time.Time
		if err := rows.Scan(
			&st.ID, &st.UserID, &st.Name, &st.Email, &st.IsActive,
			&st.RollNo, &st.ClassID, &st.ClassName, &st.ClassSection,
			&st.GuardianName, &st.GuardianPhone,
			&st.FatherName, &st.MotherName, &st.Gender, &st.Religion, &st.BloodGroup,
			&dob, &st.Address,
			&st.CreatedAt, &st.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan student: %w", err)
		}
		if dob != nil {
			formatted := dob.Format("2006-01-02")
			st.DateOfBirth = &formatted
		}
		items = append(items, st)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate students: %w", err)
	}
	return items, total, nil
}

// ListByRollNo finds students by roll number. Roll numbers are unique per class, so more than one can match.
func (r *pgStudentRepository) ListByRollNo(ctx context.Context, rollNo string) ([]models.Student, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT st.id, st.user_id, u.name, u.email, u.is_active,
		       st.roll_no, st.class_id, c.name, c.section,
		       COALESCE(st.guardian_name, ''), COALESCE(st.guardian_phone, ''),
		       COALESCE(st.father_name, ''), COALESCE(st.mother_name, ''), COALESCE(st.gender, ''),
		       COALESCE(st.religion, ''), COALESCE(st.blood_group, ''),
		       st.date_of_birth, COALESCE(st.address, ''),
		       st.created_at, st.updated_at
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = st.class_id
		WHERE st.roll_no = $1
		ORDER BY st.id
	`, rollNo)
	if err != nil {
		return nil, fmt.Errorf("find students by roll: %w", err)
	}
	defer rows.Close()

	items, _, err := scanStudents(rows, 0)
	return items, err
}
