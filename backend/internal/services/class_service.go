package services

import (
	"context"
	"errors"
	"strings"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

var (
	ErrForbidden    = errors.New("forbidden: insufficient permissions")
	ErrInvalidInput = errors.New("invalid input")
)

// ClassService handles business logic for classes.
type ClassService struct {
	repo repository.ClassRepository
}

// NewClassService creates a new ClassService.
func NewClassService(repo repository.ClassRepository) *ClassService {
	return &ClassService{repo: repo}
}

func (s *ClassService) Create(ctx context.Context, req models.ClassRequest) (*models.Class, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Section = strings.TrimSpace(req.Section)
	if req.Name == "" || req.Section == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.Create(ctx, req)
}

func (s *ClassService) GetByID(ctx context.Context, role string, userID, id int64) (*models.Class, error) {
	if role == models.RoleTeacher {
		assigned, err := s.repo.IsTeacherAssignedToClass(ctx, userID, id)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbidden
		}
	} else if role != models.RoleAdmin {
		return nil, ErrForbidden
	}

	return s.repo.GetByID(ctx, id)
}

func (s *ClassService) List(ctx context.Context, role string, userID int64, p utils.Pagination) (utils.PaginatedData[models.Class], error) {
	var (
		items []models.Class
		total int64
		err   error
	)

	switch role {
	case models.RoleAdmin:
		items, total, err = s.repo.List(ctx, p)
	case models.RoleTeacher:
		items, total, err = s.repo.ListByTeacherUserID(ctx, userID, p)
	default:
		return utils.PaginatedData[models.Class]{}, ErrForbidden
	}
	if err != nil {
		return utils.PaginatedData[models.Class]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *ClassService) Update(ctx context.Context, id int64, req models.ClassRequest) (*models.Class, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Section = strings.TrimSpace(req.Section)
	if req.Name == "" || req.Section == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.Update(ctx, id, req)
}

func (s *ClassService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
