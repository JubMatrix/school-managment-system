package services

import (
	"context"
	"strings"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// SubjectService handles business logic for subjects.
type SubjectService struct {
	repo repository.SubjectRepository
}

// NewSubjectService creates a new SubjectService.
func NewSubjectService(repo repository.SubjectRepository) *SubjectService {
	return &SubjectService{repo: repo}
}

func (s *SubjectService) Create(ctx context.Context, req models.SubjectRequest) (*models.Subject, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.Create(ctx, req)
}

func (s *SubjectService) GetByID(ctx context.Context, role string, userID, id int64) (*models.Subject, error) {
	switch role {
	case models.RoleAdmin:
		// Allowed
	case models.RoleTeacher:
		owned, err := s.repo.IsSubjectOwnedByTeacherUser(ctx, id, userID)
		if err != nil {
			return nil, err
		}
		if !owned {
			return nil, ErrForbidden
		}
	case models.RoleStudent:
		inClass, err := s.repo.IsSubjectInStudentClass(ctx, id, userID)
		if err != nil {
			return nil, err
		}
		if !inClass {
			return nil, ErrForbidden
		}
	default:
		return nil, ErrForbidden
	}

	return s.repo.GetByID(ctx, id)
}

func (s *SubjectService) List(ctx context.Context, role string, userID int64, p utils.Pagination, classID int64) (utils.PaginatedData[models.Subject], error) {
	var (
		items []models.Subject
		total int64
		err   error
	)

	switch role {
	case models.RoleAdmin:
		items, total, err = s.repo.List(ctx, p, classID)
	case models.RoleTeacher:
		items, total, err = s.repo.ListByTeacherUserID(ctx, userID, p, classID)
	case models.RoleStudent:
		items, total, err = s.repo.ListByStudentUserID(ctx, userID, p)
	default:
		return utils.PaginatedData[models.Subject]{}, ErrForbidden
	}
	if err != nil {
		return utils.PaginatedData[models.Subject]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *SubjectService) Update(ctx context.Context, id int64, req models.SubjectRequest) (*models.Subject, error) {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.Update(ctx, id, req)
}

func (s *SubjectService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
