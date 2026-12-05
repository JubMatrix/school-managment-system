package repository

import (
	"context"
	"errors"
	"fmt"
	"github.com/JubMatrix/school-managment-system/backend/internal/database"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

var ErrStudentNotInClass = errors.New("one or more students do not belong to the specified class")

// AttendanceRepository defines persistence operations for attendance records and reports.
type AttendanceRepository interface {
	BulkUpsert(ctx context.Context, classID int64, date time.Time, markedBy int64, items []models.AttendanceMarkItem) ([]models.AttendanceRecord, error)
	List(ctx context.Context, teacherUserID, classID, studentID int64, date *time.Time, p utils.Pagination) ([]models.AttendanceRecord, int64, error)
	ListByStudent(ctx context.Context, studentID int64, from, to *time.Time) ([]models.AttendanceRecord, error)
	GetClassStudentCounts(ctx context.Context, classID int64, from, to *time.Time) ([]models.ClassStudentAttendanceSummary, error)
}

type pgAttendanceRepository struct {
	pool *database.DB
}

// NewAttendanceRepository returns a PostgreSQL-backed AttendanceRepository.
func NewAttendanceRepository(pool *database.DB) AttendanceRepository {
	return &pgAttendanceRepository{pool: pool}
}

func (r *pgAttendanceRepository) BulkUpsert(ctx context.Context, classID int64, date time.Time, markedBy int64, items []models.AttendanceMarkItem) ([]models.AttendanceRecord, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin attendance tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var classExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM classes WHERE id = $1)`, classID).Scan(&classExists); err != nil {
		return nil, fmt.Errorf("check class existence: %w", err)
	}
	if !classExists {
		return nil, ErrClassNotFound
	}

	studentIDs := make([]int64, len(items))
	for i, item := range items {
		studentIDs[i] = item.StudentID
	}

	var matchedCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM students
		WHERE class_id = $1 AND id = ANY($2)
	`, classID, studentIDs).Scan(&matchedCount); err != nil {
		return nil, fmt.Errorf("verify students in class: %w", err)
	}
	if matchedCount != len(items) {
		return nil, ErrStudentNotInClass
	}

	const upsertQuery = `
		INSERT INTO attendance (student_id, class_id, date, status, marked_by)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (student_id, date)
		DO UPDATE SET
			class_id = EXCLUDED.class_id,
			status = EXCLUDED.status,
			marked_by = EXCLUDED.marked_by,
			updated_at = NOW()
		RETURNING id
	`

	recordIDs := make([]int64, len(items))
	for i, item := range items {
		if err := tx.QueryRow(ctx, upsertQuery, item.StudentID, classID, date, item.Status, markedBy).Scan(&recordIDs[i]); err != nil {
			return nil, fmt.Errorf("upsert attendance for student %d: %w", item.StudentID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit attendance tx: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT a.id, a.student_id, u.name, st.roll_no,
		       a.class_id, c.name, c.section,
		       a.date, a.status, a.marked_by, mu.name,
		       a.created_at, a.updated_at
		FROM attendance a
		INNER JOIN students st ON st.id = a.student_id
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = a.class_id
		INNER JOIN users mu ON mu.id = a.marked_by
		WHERE a.id = ANY($1)
		ORDER BY st.roll_no ASC
	`, recordIDs)
	if err != nil {
		return nil, fmt.Errorf("fetch marked attendance: %w", err)
	}
	defer rows.Close()

	return scanAttendanceRecords(rows)
}

func (r *pgAttendanceRepository) List(ctx context.Context, teacherUserID, classID, studentID int64, date *time.Time, p utils.Pagination) ([]models.AttendanceRecord, int64, error) {
	searchPattern := "%" + p.Search + "%"

	const countQuery = `
		SELECT COUNT(DISTINCT a.id)
		FROM attendance a
		INNER JOIN students st ON st.id = a.student_id
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = a.class_id
		WHERE ($1 = 0 OR EXISTS (
			SELECT 1 FROM subjects sub
			INNER JOIN teachers t ON t.id = sub.teacher_id
			WHERE sub.class_id = a.class_id AND t.user_id = $1
		))
		  AND ($2 = 0 OR a.class_id = $2)
		  AND ($3 = 0 OR a.student_id = $3)
		  AND ($4::date IS NULL OR a.date = $4::date)
		  AND ($5 = '' OR u.name ILIKE $6 OR st.roll_no ILIKE $6)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, teacherUserID, classID, studentID, date, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count attendance: %w", err)
	}

	const listQuery = `
		SELECT a.id, a.student_id, u.name, st.roll_no,
		       a.class_id, c.name, c.section,
		       a.date, a.status, a.marked_by, mu.name,
		       a.created_at, a.updated_at
		FROM attendance a
		INNER JOIN students st ON st.id = a.student_id
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = a.class_id
		INNER JOIN users mu ON mu.id = a.marked_by
		WHERE ($1 = 0 OR EXISTS (
			SELECT 1 FROM subjects sub
			INNER JOIN teachers t ON t.id = sub.teacher_id
			WHERE sub.class_id = a.class_id AND t.user_id = $1
		))
		  AND ($2 = 0 OR a.class_id = $2)
		  AND ($3 = 0 OR a.student_id = $3)
		  AND ($4::date IS NULL OR a.date = $4::date)
		  AND ($5 = '' OR u.name ILIKE $6 OR st.roll_no ILIKE $6)
		ORDER BY a.date DESC, st.roll_no ASC
		LIMIT $7 OFFSET $8
	`
	rows, err := r.pool.Query(ctx, listQuery, teacherUserID, classID, studentID, date, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list attendance: %w", err)
	}
	defer rows.Close()

	records, err := scanAttendanceRecords(rows)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (r *pgAttendanceRepository) ListByStudent(ctx context.Context, studentID int64, from, to *time.Time) ([]models.AttendanceRecord, error) {
	const query = `
		SELECT a.id, a.student_id, u.name, st.roll_no,
		       a.class_id, c.name, c.section,
		       a.date, a.status, a.marked_by, mu.name,
		       a.created_at, a.updated_at
		FROM attendance a
		INNER JOIN students st ON st.id = a.student_id
		INNER JOIN users u ON u.id = st.user_id
		INNER JOIN classes c ON c.id = a.class_id
		INNER JOIN users mu ON mu.id = a.marked_by
		WHERE a.student_id = $1
		  AND ($2::date IS NULL OR a.date >= $2::date)
		  AND ($3::date IS NULL OR a.date <= $3::date)
		ORDER BY a.date DESC
	`
	rows, err := r.pool.Query(ctx, query, studentID, from, to)
	if err != nil {
		return nil, fmt.Errorf("list student attendance: %w", err)
	}
	defer rows.Close()

	return scanAttendanceRecords(rows)
}

func (r *pgAttendanceRepository) GetClassStudentCounts(ctx context.Context, classID int64, from, to *time.Time) ([]models.ClassStudentAttendanceSummary, error) {
	const query = `
		SELECT st.id, u.name, st.roll_no,
		       COUNT(a.id)::int AS total_days,
		       COUNT(a.id) FILTER (WHERE a.status = 'present')::int AS present_days,
		       COUNT(a.id) FILTER (WHERE a.status = 'absent')::int AS absent_days,
		       COUNT(a.id) FILTER (WHERE a.status = 'late')::int AS late_days
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		LEFT JOIN attendance a
		  ON a.student_id = st.id
		 AND ($2::date IS NULL OR a.date >= $2::date)
		 AND ($3::date IS NULL OR a.date <= $3::date)
		WHERE st.class_id = $1
		GROUP BY st.id, u.name, st.roll_no
		ORDER BY st.roll_no ASC
	`
	rows, err := r.pool.Query(ctx, query, classID, from, to)
	if err != nil {
		return nil, fmt.Errorf("get class attendance counts: %w", err)
	}
	defer rows.Close()

	var items []models.ClassStudentAttendanceSummary
	for rows.Next() {
		var s models.ClassStudentAttendanceSummary
		if err := rows.Scan(
			&s.StudentID, &s.StudentName, &s.RollNo,
			&s.TotalDays, &s.PresentDays, &s.AbsentDays, &s.LateDays,
		); err != nil {
			return nil, fmt.Errorf("scan class attendance summary: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate class attendance summary: %w", err)
	}
	return items, nil
}

func scanAttendanceRecords(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]models.AttendanceRecord, error) {
	var records []models.AttendanceRecord
	for rows.Next() {
		var rec models.AttendanceRecord
		var dateVal time.Time
		if err := rows.Scan(
			&rec.ID, &rec.StudentID, &rec.StudentName, &rec.RollNo,
			&rec.ClassID, &rec.ClassName, &rec.ClassSection,
			&dateVal, &rec.Status, &rec.MarkedBy, &rec.MarkedByName,
			&rec.CreatedAt, &rec.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan attendance record: %w", err)
		}
		rec.Date = dateVal.Format("2006-01-02")
		records = append(records, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate attendance records: %w", err)
	}
	return records, nil
}
