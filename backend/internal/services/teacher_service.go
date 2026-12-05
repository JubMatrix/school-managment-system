package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// TeacherService handles business logic for teachers.
type TeacherService struct {
	repo repository.TeacherRepository
}

// NewTeacherService creates a new TeacherService.
func NewTeacherService(repo repository.TeacherRepository) *TeacherService {
	return &TeacherService{repo: repo}
}

func (s *TeacherService) Create(ctx context.Context, req models.CreateTeacherRequest) (*models.Teacher, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash teacher password: %w", err)
	}

	return s.repo.Create(
		ctx,
		name,
		email,
		hash,
		strings.TrimSpace(req.Phone),
		strings.TrimSpace(req.Qualification),
		strings.TrimSpace(req.Designation),
	)
}

func (s *TeacherService) GetByID(ctx context.Context, id int64) (*models.Teacher, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TeacherService) List(ctx context.Context, p utils.Pagination) (utils.PaginatedData[models.Teacher], error) {
	items, total, err := s.repo.List(ctx, p)
	if err != nil {
		return utils.PaginatedData[models.Teacher]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *TeacherService) Update(ctx context.Context, id int64, req models.UpdateTeacherRequest) (*models.Teacher, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)
	if name == "" || email == "" {
		return nil, ErrInvalidInput
	}

	return s.repo.Update(
		ctx,
		id,
		name,
		email,
		req.IsActive,
		strings.TrimSpace(req.Phone),
		strings.TrimSpace(req.Qualification),
		strings.TrimSpace(req.Designation),
	)
}

func (s *TeacherService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
