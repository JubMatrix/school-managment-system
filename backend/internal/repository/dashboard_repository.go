package repository

import (
	"context"
	"fmt"
	"github.com/JubMatrix/school-managment-system/backend/internal/database"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
)

// DashboardRepository runs the small aggregate queries used by dashboards.
type DashboardRepository interface {
	BloodGroups(ctx context.Context, classIDs []int64) ([]models.LabelCount, error)
	StudentsPerClass(ctx context.Context, classIDs []int64) ([]models.LabelCount, error)
	RecentAttendance(ctx context.Context, classIDs []int64, days int) ([]models.DayAttendance, error)
	FeeTotals(ctx context.Context) (*models.FeeTotals, error)
	TeacherClassIDs(ctx context.Context, teacherUserID int64) ([]int64, error)
}

type pgDashboardRepository struct {
	pool *database.DB
}

// NewDashboardRepository returns a PostgreSQL-backed DashboardRepository.
func NewDashboardRepository(pool *database.DB) DashboardRepository {
	return &pgDashboardRepository{pool: pool}
}

// A nil classIDs slice means every class.

func (r *pgDashboardRepository) BloodGroups(ctx context.Context, classIDs []int64) ([]models.LabelCount, error) {
	return r.labelCounts(ctx, `
		SELECT COALESCE(blood_group, 'Unknown'), COUNT(*)
		FROM students
		WHERE ($1::bigint[] IS NULL OR class_id = ANY($1))
		GROUP BY 1
		ORDER BY 2 DESC, 1
	`, classIDs)
}

func (r *pgDashboardRepository) StudentsPerClass(ctx context.Context, classIDs []int64) ([]models.LabelCount, error) {
	return r.labelCounts(ctx, `
		SELECT c.name || ' (' || c.section || ')', COUNT(st.id)
		FROM classes c
		LEFT JOIN students st ON st.class_id = c.id
		WHERE ($1::bigint[] IS NULL OR c.id = ANY($1))
		GROUP BY c.id, c.name, c.section
		ORDER BY c.id
	`, classIDs)
}

func (r *pgDashboardRepository) labelCounts(ctx context.Context, query string, classIDs []int64) ([]models.LabelCount, error) {
	rows, err := r.pool.Query(ctx, query, classIDs)
	if err != nil {
		return nil, fmt.Errorf("dashboard counts: %w", err)
	}
	defer rows.Close()

	items := []models.LabelCount{}
	for rows.Next() {
		var lc models.LabelCount
		if err := rows.Scan(&lc.Label, &lc.Count); err != nil {
			return nil, fmt.Errorf("scan dashboard count: %w", err)
		}
		items = append(items, lc)
	}
	return items, rows.Err()
}

// RecentAttendance returns the last few days that have attendance marked, oldest first.
func (r *pgDashboardRepository) RecentAttendance(ctx context.Context, classIDs []int64, days int) ([]models.DayAttendance, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT * FROM (
			SELECT strftime('%Y-%m-%d', date),
			       COUNT(*) FILTER (WHERE status = 'present'),
			       COUNT(*) FILTER (WHERE status = 'late'),
			       COUNT(*) FILTER (WHERE status = 'absent'),
			       COUNT(*)
			FROM attendance
			WHERE ($1::bigint[] IS NULL OR class_id = ANY($1))
			GROUP BY date
			ORDER BY date DESC
			LIMIT $2
		) d ORDER BY 1
	`, classIDs, days)
	if err != nil {
		return nil, fmt.Errorf("recent attendance: %w", err)
	}
	defer rows.Close()

	items := []models.DayAttendance{}
	for rows.Next() {
		var d models.DayAttendance
		if err := rows.Scan(&d.Date, &d.Present, &d.Late, &d.Absent, &d.Marked); err != nil {
			return nil, fmt.Errorf("scan attendance day: %w", err)
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (r *pgDashboardRepository) FeeTotals(ctx context.Context) (*models.FeeTotals, error) {
	var t models.FeeTotals
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount) FILTER (WHERE status = 'paid'), 0)::float8,
		       COALESCE(SUM(amount) FILTER (WHERE status = 'unpaid'), 0)::float8,
		       COUNT(*) FILTER (WHERE status = 'unpaid'),
		       COUNT(*) FILTER (WHERE status = 'unpaid' AND due_date < CURRENT_DATE)
		FROM fees
	`).Scan(&t.PaidAmount, &t.DueAmount, &t.UnpaidCount, &t.OverdueCount)
	if err != nil {
		return nil, fmt.Errorf("fee totals: %w", err)
	}
	return &t, nil
}

func (r *pgDashboardRepository) TeacherClassIDs(ctx context.Context, teacherUserID int64) ([]int64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT s.class_id
		FROM subjects s
		INNER JOIN teachers t ON t.id = s.teacher_id
		WHERE t.user_id = $1
		ORDER BY 1
	`, teacherUserID)
	if err != nil {
		return nil, fmt.Errorf("teacher classes: %w", err)
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan teacher class: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
