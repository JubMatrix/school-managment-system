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

var ErrNoticeNotFound = errors.New("notice not found")

// NoticeRepository defines persistence operations for notices.
type NoticeRepository interface {
	Create(ctx context.Context, req models.NoticeRequest, createdBy int64) (*models.Notice, error)
	GetByID(ctx context.Context, id int64) (*models.Notice, error)
	List(ctx context.Context, p utils.Pagination, audiences []string, category string) ([]models.Notice, int64, error)
	Update(ctx context.Context, id int64, req models.NoticeRequest) (*models.Notice, error)
	Delete(ctx context.Context, id int64) error
}

type pgNoticeRepository struct {
	pool *database.DB
}

// NewNoticeRepository returns a PostgreSQL-backed NoticeRepository.
func NewNoticeRepository(pool *database.DB) NoticeRepository {
	return &pgNoticeRepository{pool: pool}
}

const noticeSelect = `
	SELECT n.id, n.title, n.body, n.audience, n.category, n.is_important,
	       n.created_by, u.name, n.created_at, n.updated_at
	FROM notices n
	INNER JOIN users u ON u.id = n.created_by
`

func scanNotice(row database.Row) (*models.Notice, error) {
	var n models.Notice
	if err := row.Scan(&n.ID, &n.Title, &n.Body, &n.Audience, &n.Category, &n.IsImportant,
		&n.CreatedBy, &n.CreatedByName, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *pgNoticeRepository) Create(ctx context.Context, req models.NoticeRequest, createdBy int64) (*models.Notice, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		INSERT INTO notices (title, body, audience, category, is_important, created_by)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, req.Title, req.Body, req.Audience, req.Category, req.IsImportant, createdBy).Scan(&id)
	if err != nil {
		return nil, fmt.Errorf("create notice: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *pgNoticeRepository) GetByID(ctx context.Context, id int64) (*models.Notice, error) {
	n, err := scanNotice(r.pool.QueryRow(ctx, noticeSelect+` WHERE n.id = $1`, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoticeNotFound
		}
		return nil, fmt.Errorf("get notice: %w", err)
	}
	return n, nil
}

// List returns notices for the given audiences (newest first), optionally one category only.
func (r *pgNoticeRepository) List(ctx context.Context, p utils.Pagination, audiences []string, category string) ([]models.Notice, int64, error) {
	searchPattern := "%" + p.Search + "%"
	const where = `
		WHERE n.audience = ANY($1)
		  AND ($2 = '' OR n.category = $2)
		  AND ($3 = '' OR n.title ILIKE $4 OR n.body ILIKE $4)
	`
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notices n`+where,
		audiences, category, p.Search, searchPattern).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count notices: %w", err)
	}

	rows, err := r.pool.Query(ctx, noticeSelect+where+`
		ORDER BY n.created_at DESC, n.id DESC
		LIMIT $5 OFFSET $6
	`, audiences, category, p.Search, searchPattern, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list notices: %w", err)
	}
	defer rows.Close()

	var items []models.Notice
	for rows.Next() {
		n, err := scanNotice(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan notice: %w", err)
		}
		items = append(items, *n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate notices: %w", err)
	}
	return items, total, nil
}

func (r *pgNoticeRepository) Update(ctx context.Context, id int64, req models.NoticeRequest) (*models.Notice, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE notices
		SET title = $1, body = $2, audience = $3, category = $4, is_important = $5, updated_at = NOW()
		WHERE id = $6
	`, req.Title, req.Body, req.Audience, req.Category, req.IsImportant, id)
	if err != nil {
		return nil, fmt.Errorf("update notice: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNoticeNotFound
	}
	return r.GetByID(ctx, id)
}

func (r *pgNoticeRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM notices WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete notice: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNoticeNotFound
	}
	return nil
}
