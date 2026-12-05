package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/JubMatrix/school-managment-system/backend/internal/database"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// SiteRepository holds the public website data: forms, visitor counter and headline numbers.
type SiteRepository interface {
	CreateAdmission(ctx context.Context, req models.AdmissionRequest) (*models.AdmissionEnquiry, error)
	ListAdmissions(ctx context.Context, p utils.Pagination) ([]models.AdmissionEnquiry, int64, error)
	DeleteAdmission(ctx context.Context, id int64) error
	CreateMessage(ctx context.Context, req models.ContactRequest) (*models.ContactMessage, error)
	ListMessages(ctx context.Context, p utils.Pagination) ([]models.ContactMessage, int64, error)
	DeleteMessage(ctx context.Context, id int64) error
	AddVisitor(ctx context.Context) (int64, error)
	Visitors(ctx context.Context) (int64, error)
	Counts(ctx context.Context) (*models.SchoolCounts, error)
	PublicTeachers(ctx context.Context) ([]models.PublicTeacher, error)
}

type pgSiteRepository struct {
	pool *database.DB
}

// NewSiteRepository returns a PostgreSQL-backed SiteRepository.
func NewSiteRepository(pool *database.DB) SiteRepository {
	return &pgSiteRepository{pool: pool}
}

func (r *pgSiteRepository) CreateAdmission(ctx context.Context, req models.AdmissionRequest) (*models.AdmissionEnquiry, error) {
	a := models.AdmissionEnquiry{
		StudentName: req.StudentName, ClassWanted: req.ClassWanted, GuardianName: req.GuardianName,
		Phone: req.Phone, Email: req.Email, Message: req.Message,
	}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO admission_enquiries (student_name, class_wanted, guardian_name, phone, email, message)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))
		RETURNING id, created_at
	`, a.StudentName, a.ClassWanted, a.GuardianName, a.Phone, a.Email, a.Message).Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create admission enquiry: %w", err)
	}
	return &a, nil
}

func (r *pgSiteRepository) ListAdmissions(ctx context.Context, p utils.Pagination) ([]models.AdmissionEnquiry, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM admission_enquiries`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count admissions: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, student_name, class_wanted, guardian_name, phone, COALESCE(email, ''), COALESCE(message, ''), created_at
		FROM admission_enquiries
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list admissions: %w", err)
	}
	defer rows.Close()

	var items []models.AdmissionEnquiry
	for rows.Next() {
		var a models.AdmissionEnquiry
		if err := rows.Scan(&a.ID, &a.StudentName, &a.ClassWanted, &a.GuardianName, &a.Phone, &a.Email, &a.Message, &a.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan admission: %w", err)
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate admissions: %w", err)
	}
	return items, total, nil
}

func (r *pgSiteRepository) DeleteAdmission(ctx context.Context, id int64) error {
	return r.deleteFrom(ctx, "admission_enquiries", id)
}

func (r *pgSiteRepository) CreateMessage(ctx context.Context, req models.ContactRequest) (*models.ContactMessage, error) {
	m := models.ContactMessage{Name: req.Name, Email: req.Email, Phone: req.Phone, Subject: req.Subject, Message: req.Message}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO contact_messages (name, email, phone, subject, message)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), $4, $5)
		RETURNING id, created_at
	`, m.Name, m.Email, m.Phone, m.Subject, m.Message).Scan(&m.ID, &m.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create contact message: %w", err)
	}
	return &m, nil
}

func (r *pgSiteRepository) ListMessages(ctx context.Context, p utils.Pagination) ([]models.ContactMessage, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM contact_messages`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count messages: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, COALESCE(email, ''), COALESCE(phone, ''), subject, message, created_at
		FROM contact_messages
		ORDER BY created_at DESC, id DESC
		LIMIT $1 OFFSET $2
	`, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list messages: %w", err)
	}
	defer rows.Close()

	var items []models.ContactMessage
	for rows.Next() {
		var m models.ContactMessage
		if err := rows.Scan(&m.ID, &m.Name, &m.Email, &m.Phone, &m.Subject, &m.Message, &m.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan message: %w", err)
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate messages: %w", err)
	}
	return items, total, nil
}

func (r *pgSiteRepository) DeleteMessage(ctx context.Context, id int64) error {
	return r.deleteFrom(ctx, "contact_messages", id)
}

// deleteFrom is only called with the fixed table names above, never with user input.
func (r *pgSiteRepository) deleteFrom(ctx context.Context, table string, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM `+table+` WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete from %s: %w", table, err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *pgSiteRepository) AddVisitor(ctx context.Context) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO site_stats (key, value) VALUES ('visitors', 1)
		ON CONFLICT (key) DO UPDATE SET value = site_stats.value + 1, updated_at = NOW()
		RETURNING value
	`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("add visitor: %w", err)
	}
	return n, nil
}

func (r *pgSiteRepository) Visitors(ctx context.Context) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `SELECT COALESCE((SELECT value FROM site_stats WHERE key = 'visitors'), 0)`).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("read visitors: %w", err)
	}
	return n, nil
}

func (r *pgSiteRepository) Counts(ctx context.Context) (*models.SchoolCounts, error) {
	var c models.SchoolCounts
	err := r.pool.QueryRow(ctx, `
		SELECT
		  (SELECT COUNT(*) FROM students st INNER JOIN users u ON u.id = st.user_id WHERE u.is_active),
		  (SELECT COUNT(*) FROM teachers t INNER JOIN users u ON u.id = t.user_id WHERE u.is_active),
		  (SELECT COUNT(*) FROM classes),
		  (SELECT COUNT(*) FROM subjects),
		  (SELECT COUNT(*) FROM notices),
		  (SELECT COUNT(*) FROM admission_enquiries),
		  (SELECT COUNT(*) FROM contact_messages),
		  (SELECT COUNT(*) FROM exams),
		  (SELECT COUNT(*) FROM students WHERE gender = 'Male'),
		  (SELECT COUNT(*) FROM students WHERE gender = 'Female')
	`).Scan(&c.Students, &c.Teachers, &c.Classes, &c.Subjects, &c.Notices, &c.Admissions, &c.Messages, &c.Exams,
		&c.MaleCount, &c.FemaleCount)
	if err != nil {
		return nil, fmt.Errorf("school counts: %w", err)
	}
	return &c, nil
}

func (r *pgSiteRepository) PublicTeachers(ctx context.Context) ([]models.PublicTeacher, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT t.id, u.name, COALESCE(t.designation, ''), COALESCE(t.qualification, ''),
		       (SELECT json_group_array(name) FROM (
		            SELECT DISTINCT s.name FROM subjects s WHERE s.teacher_id = t.id ORDER BY s.name))
		FROM teachers t
		INNER JOIN users u ON u.id = t.user_id
		WHERE u.is_active
		ORDER BY CASE t.designation
		           WHEN 'Headmaster' THEN 0 WHEN 'Assistant Headmaster' THEN 1
		           WHEN 'Senior Teacher' THEN 2 ELSE 3 END, t.id
	`)
	if err != nil {
		return nil, fmt.Errorf("list public teachers: %w", err)
	}
	defer rows.Close()

	items := []models.PublicTeacher{}
	for rows.Next() {
		var t models.PublicTeacher
		var subjects string
		if err := rows.Scan(&t.ID, &t.Name, &t.Designation, &t.Qualification, &subjects); err != nil {
			return nil, fmt.Errorf("scan public teacher: %w", err)
		}
		t.Subjects = []string{}
		if err := json.Unmarshal([]byte(subjects), &t.Subjects); err != nil {
			return nil, fmt.Errorf("read teacher subjects: %w", err)
		}
		items = append(items, t)
	}
	return items, rows.Err()
}
