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
	ErrClassNotFound = errors.New("class not found")
	ErrClassExists   = errors.New("class with this name and section already exists")
	ErrClassInUse    = errors.New("cannot delete class with enrolled students or records")
)

// ClassRepository defines persistence operations for classes.
type ClassRepository interface {
	Create(ctx context.Context, req models.ClassRequest) (*models.Class, error)
	GetByID(ctx context.Context, id int64) (*models.Class, error)
	List(ctx context.Context, p utils.Pagination) ([]models.Class, int64, error)
	ListByTeacherUserID(ctx context.Context, teacherUserID int64, p utils.Pagination) ([]models.Class, int64, error)
	Update(ctx context.Context, id int64, req models.ClassRequest) (*models.Class, error)
	Delete(ctx context.Context, id int64) error
	IsTeacherAssignedToClass(ctx context.Context, teacherUserID, classID int64) (bool, error)
}

type pgClassRepository struct {
	pool *database.DB
}

// NewClassRepository returns a PostgreSQL-backed ClassRepository.
func NewClassRepository(pool *database.DB) ClassRepository {
	return &pgClassRepository{pool: pool}
}

func (r *pgClassRepository) Create(ctx context.Context, req models.ClassRequest) (*models.Class, error) {
	const query = `
		INSERT INTO classes (name, section)
		VALUES ($1, $2)
		RETURNING id, name, section, created_at, updated_at
	`
	var c models.Class
	err := r.pool.QueryRow(ctx, query, req.Name, req.Section).Scan(
		&c.ID, &c.Name, &c.Section, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23505" {
			return nil, ErrClassExists
		}
		return nil, fmt.Errorf("create class: %w", err)
	}
	return &c, nil
}

func (r *pgClassRepository) GetByID(ctx context.Context, id int64) (*models.Class, error) {
	const query = `
		SELECT id, name, section, created_at, updated_at
		FROM classes
		WHERE id = $1
	`
	var c models.Class
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&c.ID, &c.Name, &c.Section, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotFound
		}
		return nil, fmt.Errorf("get class by id: %w", err)
	}
	return &c, nil
}

func (r *pgClassRepository) List(ctx context.Context, p utils.Pagination) ([]models.Class, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(*)
		FROM classes
		WHERE ($1 = '' OR name ILIKE $2 OR section ILIKE $2)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count classes: %w", err)
	}

	const listQuery = `
		SELECT id, name, section, created_at, updated_at
		FROM classes
		WHERE ($1 = '' OR name ILIKE $2 OR section ILIKE $2)
		ORDER BY name ASC, section ASC
		LIMIT $3 OFFSET $4
	`
	rows, err := r.pool.Query(ctx, listQuery, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list classes: %w", err)
	}
	defer rows.Close()

	var items []models.Class
	for rows.Next() {
		var c models.Class
		if err := rows.Scan(&c.ID, &c.Name, &c.Section, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan class: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate classes: %w", err)
	}
	return items, total, nil
}

func (r *pgClassRepository) ListByTeacherUserID(ctx context.Context, teacherUserID int64, p utils.Pagination) ([]models.Class, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(DISTINCT c.id)
		FROM classes c
		INNER JOIN subjects s ON s.class_id = c.id
		INNER JOIN teachers t ON t.id = s.teacher_id
		WHERE t.user_id = $1
		  AND ($2 = '' OR c.name ILIKE $3 OR c.section ILIKE $3)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, teacherUserID, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count teacher classes: %w", err)
	}

	const listQuery = `
		SELECT DISTINCT c.id, c.name, c.section, c.created_at, c.updated_at
		FROM classes c
		INNER JOIN subjects s ON s.class_id = c.id
		INNER JOIN teachers t ON t.id = s.teacher_id
		WHERE t.user_id = $1
		  AND ($2 = '' OR c.name ILIKE $3 OR c.section ILIKE $3)
		ORDER BY c.name ASC, c.section ASC
		LIMIT $4 OFFSET $5
	`
	rows, err := r.pool.Query(ctx, listQuery, teacherUserID, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list teacher classes: %w", err)
	}
	defer rows.Close()

	var items []models.Class
	for rows.Next() {
		var c models.Class
		if err := rows.Scan(&c.ID, &c.Name, &c.Section, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan teacher class: %w", err)
		}
		items = append(items, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate teacher classes: %w", err)
	}
	return items, total, nil
}

func (r *pgClassRepository) Update(ctx context.Context, id int64, req models.ClassRequest) (*models.Class, error) {
	const query = `
		UPDATE classes
		SET name = $1, section = $2, updated_at = NOW()
		WHERE id = $3
		RETURNING id, name, section, created_at, updated_at
	`
	var c models.Class
	err := r.pool.QueryRow(ctx, query, req.Name, req.Section, id).Scan(
		&c.ID, &c.Name, &c.Section, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrClassNotFound
		}
		if code, _ := pgErrorCode(err); code == "23505" {
			return nil, ErrClassExists
		}
		return nil, fmt.Errorf("update class: %w", err)
	}
	return &c, nil
}

func (r *pgClassRepository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM classes WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return ErrClassInUse
		}
		return fmt.Errorf("delete class: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrClassNotFound
	}
	return nil
}

func (r *pgClassRepository) IsTeacherAssignedToClass(ctx context.Context, teacherUserID, classID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM subjects s
			INNER JOIN teachers t ON t.id = s.teacher_id
			WHERE t.user_id = $1 AND s.class_id = $2
		)
	`
	var exists bool
	if err := r.pool.QueryRow(ctx, query, teacherUserID, classID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check teacher assigned to class: %w", err)
	}
	return exists, nil
}
