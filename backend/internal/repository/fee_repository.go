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

var ErrFeeNotFound = errors.New("fee not found")

// FeeFilter narrows a fee list. Zero values mean "any".
type FeeFilter struct {
	StudentID int64
	ClassID   int64
	Status    string
}

// FeeRepository defines persistence operations for fees.
type FeeRepository interface {
	Create(ctx context.Context, studentID int64, title string, amount float64, due time.Time) (*models.Fee, error)
	CreateForClass(ctx context.Context, classID int64, title string, amount float64, due time.Time) (int64, error)
	GetByID(ctx context.Context, id int64) (*models.Fee, error)
	List(ctx context.Context, p utils.Pagination, f FeeFilter) ([]models.Fee, int64, error)
	ListByStudent(ctx context.Context, studentID int64) ([]models.Fee, error)
	Update(ctx context.Context, id, studentID int64, title string, amount float64, due time.Time) (*models.Fee, error)
	SetStatus(ctx context.Context, id int64, status string) (*models.Fee, error)
	Delete(ctx context.Context, id int64) error
}

type pgFeeRepository struct {
	pool *database.DB
}

// NewFeeRepository returns a PostgreSQL-backed FeeRepository.
func NewFeeRepository(pool *database.DB) FeeRepository {
	return &pgFeeRepository{pool: pool}
}

const feeSelect = `
	SELECT f.id, f.student_id, u.name, st.roll_no, st.class_id, c.name, c.section,
	       f.title, f.amount::float8, f.due_date, f.status, f.paid_at, f.created_at, f.updated_at
	FROM fees f
	INNER JOIN students st ON st.id = f.student_id
	INNER JOIN users u ON u.id = st.user_id
	INNER JOIN classes c ON c.id = st.class_id
`

func scanFee(row database.Row) (*models.Fee, error) {
	var f models.Fee
	var due time.Time
	if err := row.Scan(&f.ID, &f.StudentID, &f.StudentName, &f.RollNo, &f.ClassID, &f.ClassName, &f.ClassSection,
		&f.Title, &f.Amount, &due, &f.Status, &f.PaidAt, &f.CreatedAt, &f.UpdatedAt); err != nil {
		return nil, err
	}
	f.DueDate = due.Format("2006-01-02")
	return &f, nil
}

func (r *pgFeeRepository) Create(ctx context.Context, studentID int64, title string, amount float64, due time.Time) (*models.Fee, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO fees (student_id, title, amount, due_date) VALUES ($1, $2, $3, $4) RETURNING id
	`, studentID, title, amount, due).Scan(&id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("create fee: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *pgFeeRepository) CreateForClass(ctx context.Context, classID int64, title string, amount float64, due time.Time) (int64, error) {
	tag, err := r.pool.Exec(ctx, `
		INSERT INTO fees (student_id, title, amount, due_date)
		SELECT st.id, $2, $3, $4
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		WHERE st.class_id = $1 AND u.is_active
	`, classID, title, amount, due)
	if err != nil {
		return 0, fmt.Errorf("create class fees: %w", err)
	}
	return tag.RowsAffected(), nil
}

func (r *pgFeeRepository) GetByID(ctx context.Context, id int64) (*models.Fee, error) {
	f, err := scanFee(r.pool.QueryRow(ctx, feeSelect+` WHERE f.id = $1`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrFeeNotFound
		}
		return nil, fmt.Errorf("get fee: %w", err)
	}
	return f, nil
}

func (r *pgFeeRepository) List(ctx context.Context, p utils.Pagination, f FeeFilter) ([]models.Fee, int64, error) {
	searchPattern := "%" + p.Search + "%"
	const where = `
		WHERE ($1 = 0 OR f.student_id = $1)
		  AND ($2 = 0 OR st.class_id = $2)
		  AND ($3 = '' OR f.status = $3)
		  AND ($4 = '' OR u.name ILIKE $5 OR st.roll_no ILIKE $5 OR f.title ILIKE $5)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM fees f
		INNER JOIN students st ON st.id = f.student_id
		INNER JOIN users u ON u.id = st.user_id
	`+where, f.StudentID, f.ClassID, f.Status, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count fees: %w", err)
	}

	rows, err := r.pool.Query(ctx, feeSelect+where+`
		ORDER BY f.due_date DESC, c.name, c.section, st.roll_no
		LIMIT $6 OFFSET $7
	`, f.StudentID, f.ClassID, f.Status, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list fees: %w", err)
	}
	defer rows.Close()
	items, err := collectFees(rows)
	return items, total, err
}

func (r *pgFeeRepository) ListByStudent(ctx context.Context, studentID int64) ([]models.Fee, error) {
	rows, err := r.pool.Query(ctx, feeSelect+` WHERE f.student_id = $1 ORDER BY f.due_date DESC, f.id DESC`, studentID)
	if err != nil {
		return nil, fmt.Errorf("list student fees: %w", err)
	}
	defer rows.Close()
	return collectFees(rows)
}

func collectFees(rows *sql.Rows) ([]models.Fee, error) {
	var items []models.Fee
	for rows.Next() {
		f, err := scanFee(rows)
		if err != nil {
			return nil, fmt.Errorf("scan fee: %w", err)
		}
		items = append(items, *f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate fees: %w", err)
	}
	return items, nil
}

func (r *pgFeeRepository) Update(ctx context.Context, id, studentID int64, title string, amount float64, due time.Time) (*models.Fee, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE fees SET student_id = $1, title = $2, amount = $3, due_date = $4, updated_at = NOW() WHERE id = $5
	`, studentID, title, amount, due, id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("update fee: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrFeeNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *pgFeeRepository) SetStatus(ctx context.Context, id int64, status string) (*models.Fee, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE fees
		SET status = $1,
		    paid_at = CASE WHEN $2 THEN COALESCE(paid_at, NOW()) ELSE NULL END,
		    updated_at = NOW()
		WHERE id = $3
	`, status, status == models.FeePaid, id)
	if err != nil {
		return nil, fmt.Errorf("set fee status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrFeeNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *pgFeeRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM fees WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete fee: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrFeeNotFound
	}
	return nil
}
