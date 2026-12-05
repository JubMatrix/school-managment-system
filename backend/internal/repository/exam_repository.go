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
	ErrExamNotFound   = errors.New("exam not found")
	ErrMarkMismatch   = errors.New("student and subject must both belong to the exam's class")
	ErrMarksOverTotal = errors.New("marks obtained cannot be more than total marks")
)

// ExamRepository defines persistence operations for exams and marks.
type ExamRepository interface {
	Create(ctx context.Context, name string, classID int64, date time.Time) (*models.Exam, error)
	GetByID(ctx context.Context, id int64) (*models.Exam, error)
	List(ctx context.Context, p utils.Pagination, classID, teacherUserID int64) ([]models.Exam, int64, error)
	Update(ctx context.Context, id int64, name string, classID int64, date time.Time) (*models.Exam, error)
	Delete(ctx context.Context, id int64) error
	SaveMarks(ctx context.Context, exam *models.Exam, marks []models.MarkEntry) error
	ListMarksByExam(ctx context.Context, examID int64) ([]models.MarkRow, error)
	ListMarksByStudent(ctx context.Context, studentID int64) ([]models.MarkRow, error)
	ListSubjectsByClass(ctx context.Context, classID int64) ([]models.Subject, error)
	ListClassStudents(ctx context.Context, classID int64) ([]models.ClassResultRow, error)
	LatestExamIDs(ctx context.Context) ([]int64, error)
}

type pgExamRepository struct {
	pool *database.DB
}

// NewExamRepository returns a PostgreSQL-backed ExamRepository.
func NewExamRepository(pool *database.DB) ExamRepository {
	return &pgExamRepository{pool: pool}
}

const examColumns = `
	e.id, e.name, e.class_id, c.name, c.section, e.exam_date, e.created_at, e.updated_at
`

func scanExam(row database.Row) (*models.Exam, error) {
	var e models.Exam
	var date time.Time
	if err := row.Scan(&e.ID, &e.Name, &e.ClassID, &e.ClassName, &e.ClassSection, &date, &e.CreatedAt, &e.UpdatedAt); err != nil {
		return nil, err
	}
	e.ExamDate = date.Format("2006-01-02")
	return &e, nil
}

func (r *pgExamRepository) Create(ctx context.Context, name string, classID int64, date time.Time) (*models.Exam, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO exams (name, class_id, exam_date) VALUES ($1, $2, $3) RETURNING id
	`, name, classID, date).Scan(&id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("create exam: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *pgExamRepository) GetByID(ctx context.Context, id int64) (*models.Exam, error) {
	e, err := scanExam(r.pool.QueryRow(ctx, `
		SELECT `+examColumns+`
		FROM exams e
		INNER JOIN classes c ON c.id = e.class_id
		WHERE e.id = $1
	`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrExamNotFound
		}
		return nil, fmt.Errorf("get exam: %w", err)
	}
	return e, nil
}

// List returns exams, optionally only one class. A teacherUserID > 0 limits it to classes the teacher teaches.
func (r *pgExamRepository) List(ctx context.Context, p utils.Pagination, classID, teacherUserID int64) ([]models.Exam, int64, error) {
	searchPattern := "%" + p.Search + "%"
	const where = `
		WHERE ($1 = 0 OR e.class_id = $1)
		  AND ($2 = '' OR e.name ILIKE $3)
		  AND ($4 = 0 OR EXISTS (
		        SELECT 1 FROM subjects s INNER JOIN teachers t ON t.id = s.teacher_id
		        WHERE s.class_id = e.class_id AND t.user_id = $4))
	`
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM exams e`+where,
		classID, p.Search, searchPattern, teacherUserID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count exams: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT `+examColumns+`
		FROM exams e
		INNER JOIN classes c ON c.id = e.class_id
	`+where+`
		ORDER BY e.exam_date DESC, c.name ASC, c.section ASC
		LIMIT $5 OFFSET $6
	`, classID, p.Search, searchPattern, teacherUserID, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list exams: %w", err)
	}
	defer rows.Close()

	var items []models.Exam
	for rows.Next() {
		e, err := scanExam(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan exam: %w", err)
		}
		items = append(items, *e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate exams: %w", err)
	}
	return items, total, nil
}

func (r *pgExamRepository) Update(ctx context.Context, id int64, name string, classID int64, date time.Time) (*models.Exam, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE exams SET name = $1, class_id = $2, exam_date = $3, updated_at = NOW() WHERE id = $4
	`, name, classID, date, id)
	if err != nil {
		if code, _ := pgErrorCode(err); code == "23503" {
			return nil, ErrBadRef
		}
		return nil, fmt.Errorf("update exam: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrExamNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *pgExamRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM exams WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete exam: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrExamNotFound
	}
	return nil
}

// SaveMarks inserts or updates marks in one transaction. Every student and subject must be in the exam's class.
func (r *pgExamRepository) SaveMarks(ctx context.Context, exam *models.Exam, marks []models.MarkEntry) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin save marks tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const upsert = `
		INSERT INTO marks (exam_id, student_id, subject_id, marks_obtained, total_marks)
		SELECT $1, $2, $3, $4, $5
		WHERE EXISTS (SELECT 1 FROM students WHERE id = $2 AND class_id = $6)
		  AND EXISTS (SELECT 1 FROM subjects WHERE id = $3 AND class_id = $6)
		ON CONFLICT (exam_id, student_id, subject_id)
		DO UPDATE SET marks_obtained = EXCLUDED.marks_obtained,
		              total_marks = EXCLUDED.total_marks,
		              updated_at = NOW()
	`
	for _, m := range marks {
		total := 100.0
		if m.TotalMarks != nil {
			total = *m.TotalMarks
		}
		tag, err := tx.Exec(ctx, upsert, exam.ID, m.StudentID, m.SubjectID, m.MarksObtained, total, exam.ClassID)
		if err != nil {
			return fmt.Errorf("save mark: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrMarkMismatch
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit save marks tx: %w", err)
	}
	return nil
}

const markColumns = `
	m.exam_id, e.name, e.exam_date, m.student_id, m.subject_id, s.name,
	m.marks_obtained::float8, m.total_marks::float8
`

func (r *pgExamRepository) ListMarksByExam(ctx context.Context, examID int64) ([]models.MarkRow, error) {
	return r.queryMarks(ctx, `
		SELECT `+markColumns+`
		FROM marks m
		INNER JOIN exams e ON e.id = m.exam_id
		INNER JOIN subjects s ON s.id = m.subject_id
		WHERE m.exam_id = $1
		ORDER BY m.student_id, s.id
	`, examID)
}

func (r *pgExamRepository) ListMarksByStudent(ctx context.Context, studentID int64) ([]models.MarkRow, error) {
	return r.queryMarks(ctx, `
		SELECT `+markColumns+`
		FROM marks m
		INNER JOIN exams e ON e.id = m.exam_id
		INNER JOIN subjects s ON s.id = m.subject_id
		WHERE m.student_id = $1
		ORDER BY e.exam_date DESC, e.id DESC, s.id
	`, studentID)
}

func (r *pgExamRepository) queryMarks(ctx context.Context, query string, arg int64) ([]models.MarkRow, error) {
	rows, err := r.pool.Query(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("list marks: %w", err)
	}
	defer rows.Close()

	var items []models.MarkRow
	for rows.Next() {
		var m models.MarkRow
		var date time.Time
		if err := rows.Scan(&m.ExamID, &m.ExamName, &date, &m.StudentID, &m.SubjectID, &m.SubjectName,
			&m.MarksObtained, &m.TotalMarks); err != nil {
			return nil, fmt.Errorf("scan mark: %w", err)
		}
		m.ExamDate = date.Format("2006-01-02")
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate marks: %w", err)
	}
	return items, nil
}

func (r *pgExamRepository) ListSubjectsByClass(ctx context.Context, classID int64) ([]models.Subject, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.name, s.class_id, s.teacher_id, u.name, s.created_at, s.updated_at
		FROM subjects s
		INNER JOIN teachers t ON t.id = s.teacher_id
		INNER JOIN users u ON u.id = t.user_id
		WHERE s.class_id = $1
		ORDER BY s.id
	`, classID)
	if err != nil {
		return nil, fmt.Errorf("list class subjects: %w", err)
	}
	defer rows.Close()

	var items []models.Subject
	for rows.Next() {
		var s models.Subject
		if err := rows.Scan(&s.ID, &s.Name, &s.ClassID, &s.TeacherID, &s.TeacherName, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan class subject: %w", err)
		}
		items = append(items, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate class subjects: %w", err)
	}
	return items, nil
}

// ListClassStudents returns every active student of a class as empty result rows.
func (r *pgExamRepository) ListClassStudents(ctx context.Context, classID int64) ([]models.ClassResultRow, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT st.id, u.name, st.roll_no
		FROM students st
		INNER JOIN users u ON u.id = st.user_id
		WHERE st.class_id = $1 AND u.is_active
		ORDER BY st.roll_no
	`, classID)
	if err != nil {
		return nil, fmt.Errorf("list class students: %w", err)
	}
	defer rows.Close()

	var items []models.ClassResultRow
	for rows.Next() {
		var row models.ClassResultRow
		if err := rows.Scan(&row.StudentID, &row.StudentName, &row.RollNo); err != nil {
			return nil, fmt.Errorf("scan class student: %w", err)
		}
		items = append(items, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate class students: %w", err)
	}
	return items, nil
}

// LatestExamIDs returns the newest exam of every class that has marks.
func (r *pgExamRepository) LatestExamIDs(ctx context.Context) ([]int64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT (SELECT e.id FROM exams e
		        WHERE e.class_id = c.id AND EXISTS (SELECT 1 FROM marks m WHERE m.exam_id = e.id)
		        ORDER BY e.exam_date DESC, e.id DESC LIMIT 1) AS exam_id
		FROM classes c
		WHERE exam_id IS NOT NULL
		ORDER BY c.id
	`)
	if err != nil {
		return nil, fmt.Errorf("latest exams: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan latest exam: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
