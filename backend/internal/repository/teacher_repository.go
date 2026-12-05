package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/JubMatrix/school-managment-system/backend/internal/database"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

var (
	ErrTeacherNotFound = errors.New("teacher not found")
	ErrTeacherInUse    = errors.New("cannot delete teacher assigned to existing subjects")
)

// TeacherRepository defines persistence operations for teachers.
type TeacherRepository interface {
	Create(ctx context.Context, name, email, passwordHash, phone, qualification, designation string) (*models.Teacher, error)
	GetByID(ctx context.Context, id int64) (*models.Teacher, error)
	List(ctx context.Context, p utils.Pagination) ([]models.Teacher, int64, error)
	Update(ctx context.Context, id int64, name, email string, isActive *bool, phone, qualification, designation string) (*models.Teacher, error)
	Delete(ctx context.Context, id int64) error
}

type pgTeacherRepository struct {
	pool *database.DB
}

// NewTeacherRepository returns a PostgreSQL-backed TeacherRepository.
func NewTeacherRepository(pool *database.DB) TeacherRepository {
	return &pgTeacherRepository{pool: pool}
}

func (r *pgTeacherRepository) Create(ctx context.Context, name, email, passwordHash, phone, qualification, designation string) (*models.Teacher, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin teacher create tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertUser = `
		INSERT INTO users (name, email, password_hash, role, is_active)
		VALUES ($1, $2, $3, 'teacher', true)
		RETURNING id, name, email, is_active
	`
	var t models.Teacher
	if err := tx.QueryRow(ctx, insertUser, name, email, passwordHash).Scan(
		&t.UserID, &t.Name, &t.Email, &t.IsActive,
	); err != nil {
		if code, _ := pgErrorCode(err); code == "23505" {
			return nil, ErrEmailExists
		}
		return nil, fmt.Errorf("insert teacher user: %w", err)
	}

	const insertTeacher = `
		INSERT INTO teachers (user_id, phone, qualification, designation)
		VALUES ($1, $2, $3, $4)
		RETURNING id, COALESCE(phone, ''), COALESCE(qualification, ''), COALESCE(designation, ''), created_at, updated_at
	`
	if err := tx.QueryRow(ctx, insertTeacher, t.UserID, phone, qualification, designation).Scan(
		&t.ID, &t.Phone, &t.Qualification, &t.Designation, &t.CreatedAt, &t.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("insert teacher profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit teacher create tx: %w", err)
	}
	return &t, nil
}

func (r *pgTeacherRepository) GetByID(ctx context.Context, id int64) (*models.Teacher, error) {
	const query = `
		SELECT t.id, t.user_id, u.name, u.email, u.is_active,
		       COALESCE(t.phone, ''), COALESCE(t.qualification, ''), COALESCE(t.designation, ''), t.created_at, t.updated_at
		FROM teachers t
		INNER JOIN users u ON u.id = t.user_id
		WHERE t.id = $1
	`
	var t models.Teacher
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&t.ID, &t.UserID, &t.Name, &t.Email, &t.IsActive,
		&t.Phone, &t.Qualification, &t.Designation, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTeacherNotFound
		}
		return nil, fmt.Errorf("get teacher by id: %w", err)
	}
	return &t, nil
}

func (r *pgTeacherRepository) List(ctx context.Context, p utils.Pagination) ([]models.Teacher, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM teachers t
		INNER JOIN users u ON u.id = t.user_id
		WHERE ($1 = '' OR u.name ILIKE $2 OR u.email ILIKE $2 OR COALESCE(t.qualification, '') ILIKE $2)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count teachers: %w", err)
	}

	const listQuery = `
		SELECT t.id, t.user_id, u.name, u.email, u.is_active,
		       COALESCE(t.phone, ''), COALESCE(t.qualification, ''), COALESCE(t.designation, ''), t.created_at, t.updated_at
		FROM teachers t
		INNER JOIN users u ON u.id = t.user_id
		WHERE ($1 = '' OR u.name ILIKE $2 OR u.email ILIKE $2 OR COALESCE(t.qualification, '') ILIKE $2)
		ORDER BY t.id DESC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.pool.Query(ctx, listQuery, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list teachers: %w", err)
	}
	defer rows.Close()

	var items []models.Teacher
	for rows.Next() {
		var t models.Teacher
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.Name, &t.Email, &t.IsActive,
			&t.Phone, &t.Qualification, &t.Designation, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan teacher: %w", err)
		}
		items = append(items, t)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate teachers: %w", err)
	}
	return items, total, nil
}

func (r *pgTeacherRepository) Update(ctx context.Context, id int64, name, email string, isActive *bool, phone, qualification, designation string) (*models.Teacher, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin teacher update tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID int64
	var currentActive bool
	err = tx.QueryRow(ctx, `
		SELECT t.user_id, u.is_active
		FROM teachers t
		INNER JOIN users u ON u.id = t.user_id
		WHERE t.id = $1
	`, id).Scan(&userID, &currentActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTeacherNotFound
		}
		return nil, fmt.Errorf("lookup teacher for update: %w", err)
	}

	activeVal := currentActive
	if isActive != nil {
		activeVal = *isActive
	}

	var t models.Teacher
	err = tx.QueryRow(ctx, `
		UPDATE users
		SET name = $1, email = $2, is_active = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING id, name, email, is_active
	`, name, email, activeVal, userID).Scan(&t.UserID, &t.Name, &t.Email, &t.IsActive)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23505" {
			return nil, ErrEmailExists
		}
		return nil, fmt.Errorf("update teacher user: %w", err)
	}

	err = tx.QueryRow(ctx, `
		UPDATE teachers
		SET phone = $1, qualification = $2, designation = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING id, COALESCE(phone, ''), COALESCE(qualification, ''), COALESCE(designation, ''), created_at, updated_at
	`, phone, qualification, designation, id).Scan(&t.ID, &t.Phone, &t.Qualification, &t.Designation, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update teacher profile: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit teacher update tx: %w", err)
	}
	return &t, nil
}

func (r *pgTeacherRepository) Delete(ctx context.Context, id int64) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin teacher delete tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID int64
	if err := tx.QueryRow(ctx, `SELECT user_id FROM teachers WHERE id = $1`, id).Scan(&userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTeacherNotFound
		}
		return fmt.Errorf("lookup teacher for delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM teachers WHERE id = $1`, id); err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return ErrTeacherInUse
		}
		return fmt.Errorf("delete teacher profile: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID); err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return ErrTeacherInUse
		}
		return fmt.Errorf("delete teacher user: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit teacher delete tx: %w", err)
	}
	return nil
}
