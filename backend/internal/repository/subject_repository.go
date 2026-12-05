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
	ErrSubjectNotFound = errors.New("subject not found")
	ErrSubjectInUse    = errors.New("cannot delete subject referenced by marks")
)

// SubjectRepository defines persistence operations for subjects.
type SubjectRepository interface {
	Create(ctx context.Context, req models.SubjectRequest) (*models.Subject, error)
	GetByID(ctx context.Context, id int64) (*models.Subject, error)
	List(ctx context.Context, p utils.Pagination, classID int64) ([]models.Subject, int64, error)
	ListByTeacherUserID(ctx context.Context, teacherUserID int64, p utils.Pagination, classID int64) ([]models.Subject, int64, error)
	ListByStudentUserID(ctx context.Context, studentUserID int64, p utils.Pagination) ([]models.Subject, int64, error)
	Update(ctx context.Context, id int64, req models.SubjectRequest) (*models.Subject, error)
	Delete(ctx context.Context, id int64) error
	IsSubjectOwnedByTeacherUser(ctx context.Context, subjectID, teacherUserID int64) (bool, error)
	IsSubjectInStudentClass(ctx context.Context, subjectID, studentUserID int64) (bool, error)
}

type pgSubjectRepository struct {
	pool *database.DB
}

// NewSubjectRepository returns a PostgreSQL-backed SubjectRepository.
func NewSubjectRepository(pool *database.DB) SubjectRepository {
	return &pgSubjectRepository{pool: pool}
}

func (r *pgSubjectRepository) Create(ctx context.Context, req models.SubjectRequest) (*models.Subject, error) {
	const query = `
		INSERT INTO subjects (name, class_id, teacher_id)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var id int64
	err := r.pool.QueryRow(ctx, query, req.Name, req.ClassID, req.TeacherID).Scan(&id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("create subject: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *pgSubjectRepository) GetByID(ctx context.Context, id int64) (*models.Subject, error) {
	const query = `
		SELECT s.id, s.name, s.class_id, c.name, c.section, s.teacher_id, u.name, s.created_at, s.updated_at
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		WHERE s.id = $1
	`
	var s models.Subject
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.ClassID, &s.ClassName, &s.ClassSection,
		&s.TeacherID, &s.TeacherName, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubjectNotFound
		}
		return nil, fmt.Errorf("get subject by id: %w", err)
	}
	return &s, nil
}

func (r *pgSubjectRepository) List(ctx context.Context, p utils.Pagination, classID int64) ([]models.Subject, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		WHERE ($1 = 0 OR s.class_id = $1)
		  AND ($2 = '' OR s.name ILIKE $3 OR c.name ILIKE $3 OR u.name ILIKE $3)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, classID, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count subjects: %w", err)
	}

	const listQuery = `
		SELECT s.id, s.name, s.class_id, c.name, c.section, s.teacher_id, u.name, s.created_at, s.updated_at
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		WHERE ($1 = 0 OR s.class_id = $1)
		  AND ($2 = '' OR s.name ILIKE $3 OR c.name ILIKE $3 OR u.name ILIKE $3)
		ORDER BY s.id DESC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.pool.Query(ctx, listQuery, classID, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list subjects: %w", err)
	}
	defer rows.Close()

	return scanSubjects(rows, total)
}

func (r *pgSubjectRepository) ListByTeacherUserID(ctx context.Context, teacherUserID int64, p utils.Pagination, classID int64) ([]models.Subject, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		WHERE t.user_id = $1
		  AND ($2 = 0 OR s.class_id = $2)
		  AND ($3 = '' OR s.name ILIKE $4 OR c.name ILIKE $4)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, teacherUserID, classID, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count teacher subjects: %w", err)
	}

	const listQuery = `
		SELECT s.id, s.name, s.class_id, c.name, c.section, s.teacher_id, u.name, s.created_at, s.updated_at
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		WHERE t.user_id = $1
		  AND ($2 = 0 OR s.class_id = $2)
		  AND ($3 = '' OR s.name ILIKE $4 OR c.name ILIKE $4)
		ORDER BY s.id DESC
		LIMIT $5 OFFSET $6
	`
	rows, err := r.pool.Query(ctx, listQuery, teacherUserID, classID, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list teacher subjects: %w", err)
	}
	defer rows.Close()

	return scanSubjects(rows, total)
}

func (r *pgSubjectRepository) ListByStudentUserID(ctx context.Context, studentUserID int64, p utils.Pagination) ([]models.Subject, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		INNER JOIN students st ON st.class_id = s.class_id
		WHERE st.user_id = $1
		  AND ($2 = '' OR s.name ILIKE $3 OR u.name ILIKE $3)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, studentUserID, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count student subjects: %w", err)
	}

	const listQuery = `
		SELECT s.id, s.name, s.class_id, c.name, c.section, s.teacher_id, u.name, s.created_at, s.updated_at
		FROM subjects s
		INNER JOIN classes c ON c.id = s.class_id
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		INNER JOIN students st ON st.class_id = s.class_id
		WHERE st.user_id = $1
		  AND ($2 = '' OR s.name ILIKE $3 OR u.name ILIKE $3)
		ORDER BY s.id DESC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.pool.Query(ctx, listQuery, studentUserID, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list student subjects: %w", err)
	}
	defer rows.Close()

	return scanSubjects(rows, total)
}

func (r *pgSubjectRepository) Update(ctx context.Context, id int64, req models.SubjectRequest) (*models.Subject, error) {
	const query = `
		UPDATE subjects
		SET name = $1, class_id = $2, teacher_id = $3, updated_at = NOW()
		WHERE id = $4
		RETURNING id
	`
	var updatedID int64
	err := r.pool.QueryRow(ctx, query, req.Name, req.ClassID, req.TeacherID, id).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrSubjectNotFound
		}
		if code, _ := pgErrorCode(err); code == "23503" {
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("update subject: %w", err)
	}
	return r.GetByID(ctx, updatedID)
}

func (r *pgSubjectRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM subjects WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return ErrSubjectInUse
		}
		return fmt.Errorf("delete subject: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrSubjectNotFound
	}
	return nil
}

func (r *pgSubjectRepository) IsSubjectOwnedByTeacherUser(ctx context.Context, subjectID, teacherUserID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM subjects s
			INNER JOIN teachers t ON t.id = s.teacher_id
			WHERE s.id = $1 AND t.user_id = $2
		)
	`
	var exists bool
	if err := r.pool.QueryRow(ctx, query, subjectID, teacherUserID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check subject ownership: %w", err)
	}
	return exists, nil
}

func (r *pgSubjectRepository) IsSubjectInStudentClass(ctx context.Context, subjectID, studentUserID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM subjects s
			INNER JOIN students st ON st.class_id = s.class_id
			WHERE s.id = $1 AND st.user_id = $2
		)
	`
	var exists bool
	if err := r.pool.QueryRow(ctx, query, subjectID, studentUserID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check student subject class: %w", err)
	}
	return exists, nil
}

func scanSubjects(rows *sql.Rows, total int64) ([]models.Subject, int64, error) {
	var items []models.Subject
	for rows.Next() {
		var s models.Subject
		if err := rows.Scan(
			&s.ID, &s.Name, &s.ClassID, &s.ClassName, &s.ClassSection,
			&s.TeacherID, &s.TeacherName, &s.CreatedAt, &s.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan subject: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate subjects: %w", err)
	}
	return items, total, nil
}
