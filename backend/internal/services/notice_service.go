package services

import (
	"context"
	"strings"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// NoticeService handles the notice board.
type NoticeService struct {
	repo repository.NoticeRepository
}

// NewNoticeService creates a new NoticeService.
func NewNoticeService(repo repository.NoticeRepository) *NoticeService {
	return &NoticeService{repo: repo}
}

// AudiencesFor returns which notices a role may read. An empty role means a public visitor.
func AudiencesFor(role string) []string {
	switch role {
	case models.RoleAdmin:
		return []string{models.AudienceAll, models.AudienceTeachers, models.AudienceStudents}
	case models.RoleTeacher:
		return []string{models.AudienceAll, models.AudienceTeachers}
	case models.RoleStudent:
		return []string{models.AudienceAll, models.AudienceStudents}
	default:
		return []string{models.AudienceAll}
	}
}

func (s *NoticeService) List(ctx context.Context, role string, p utils.Pagination, category string) (utils.PaginatedData[models.Notice], error) {
	items, total, err := s.repo.List(ctx, p, AudiencesFor(role), strings.TrimSpace(category))
	if err != nil {
		return utils.PaginatedData[models.Notice]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *NoticeService) Create(ctx context.Context, userID int64, req models.NoticeRequest) (*models.Notice, error) {
	if err := cleanNotice(&req); err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req, userID)
}

// Update lets an admin edit any notice and a teacher edit only their own.
func (s *NoticeService) Update(ctx context.Context, role string, userID, id int64, req models.NoticeRequest) (*models.Notice, error) {
	if err := s.checkOwner(ctx, role, userID, id); err != nil {
		return nil, err
	}
	if err := cleanNotice(&req); err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req)
}

func (s *NoticeService) Delete(ctx context.Context, role string, userID, id int64) error {
	if err := s.checkOwner(ctx, role, userID, id); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id)
}

func (s *NoticeService) checkOwner(ctx context.Context, role string, userID, id int64) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if role == models.RoleAdmin || (role == models.RoleTeacher && n.CreatedBy == userID) {
		return nil
	}
	return ErrForbidden
}

func cleanNotice(req *models.NoticeRequest) error {
	req.Title = strings.TrimSpace(req.Title)
	req.Body = strings.TrimSpace(req.Body)
	if req.Title == "" || req.Body == "" {
		return ErrInvalidInput
	}
	return nil
}
