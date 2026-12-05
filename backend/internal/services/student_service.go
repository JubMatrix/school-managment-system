package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// StudentService handles business logic for students.
type StudentService struct {
	repo      repository.StudentRepository
	classRepo repository.ClassRepository
}

// NewStudentService creates a new StudentService.
func NewStudentService(repo repository.StudentRepository, classRepo repository.ClassRepository) *StudentService {
	return &StudentService{repo: repo, classRepo: classRepo}
}

func (s *StudentService) Create(ctx context.Context, req models.CreateStudentRequest) (*models.Student, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)
	rollNo := strings.TrimSpace(req.RollNo)
	if name == "" || email == "" || rollNo == "" {
		return nil, ErrInvalidInput
	}

	dob, err := parseOptionalDate(req.DateOfBirth)
	if err != nil {
		return nil, ErrInvalidInput
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash student password: %w", err)
	}

	return s.repo.Create(ctx, repository.StudentCreateInput{
		Name:          name,
		Email:         email,
		PasswordHash:  hash,
		RollNo:        rollNo,
		ClassID:       req.ClassID,
		GuardianName:  strings.TrimSpace(req.GuardianName),
		GuardianPhone: strings.TrimSpace(req.GuardianPhone),
		FatherName:    strings.TrimSpace(req.FatherName),
		MotherName:    strings.TrimSpace(req.MotherName),
		Gender:        req.Gender,
		Religion:      strings.TrimSpace(req.Religion),
		BloodGroup:    req.BloodGroup,
		DateOfBirth:   dob,
		Address:       strings.TrimSpace(req.Address),
	})
}

func (s *StudentService) GetByID(ctx context.Context, role string, userID, id int64) (*models.Student, error) {
	student, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	switch role {
	case models.RoleAdmin:
		return student, nil
	case models.RoleTeacher:
		assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, student.ClassID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbidden
		}
		return student, nil
	case models.RoleStudent:
		if student.UserID != userID {
			return nil, ErrForbidden
		}
		return student, nil
	default:
		return nil, ErrForbidden
	}
}

func (s *StudentService) GetMe(ctx context.Context, userID int64) (*models.Student, error) {
	return s.repo.GetByUserID(ctx, userID)
}

func (s *StudentService) List(ctx context.Context, role string, userID int64, p utils.Pagination, classID int64) (utils.PaginatedData[models.Student], error) {
	var (
		items []models.Student
		total int64
		err   error
	)

	switch role {
	case models.RoleAdmin:
		items, total, err = s.repo.List(ctx, p, classID)
	case models.RoleTeacher:
		if classID > 0 {
			assigned, checkErr := s.classRepo.IsTeacherAssignedToClass(ctx, userID, classID)
			if checkErr != nil {
				return utils.PaginatedData[models.Student]{}, checkErr
			}
			if !assigned {
				return utils.PaginatedData[models.Student]{}, ErrForbidden
			}
		}
		items, total, err = s.repo.ListByTeacherUserID(ctx, userID, p, classID)
	default:
		return utils.PaginatedData[models.Student]{}, ErrForbidden
	}
	if err != nil {
		return utils.PaginatedData[models.Student]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *StudentService) Update(ctx context.Context, id int64, req models.UpdateStudentRequest) (*models.Student, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)
	rollNo := strings.TrimSpace(req.RollNo)
	if name == "" || email == "" || rollNo == "" {
		return nil, ErrInvalidInput
	}

	dob, err := parseOptionalDate(req.DateOfBirth)
	if err != nil {
		return nil, ErrInvalidInput
	}

	return s.repo.Update(ctx, id, repository.StudentUpdateInput{
		Name:          name,
		Email:         email,
		IsActive:      req.IsActive,
		RollNo:        rollNo,
		ClassID:       req.ClassID,
		GuardianName:  strings.TrimSpace(req.GuardianName),
		GuardianPhone: strings.TrimSpace(req.GuardianPhone),
		FatherName:    strings.TrimSpace(req.FatherName),
		MotherName:    strings.TrimSpace(req.MotherName),
		Gender:        req.Gender,
		Religion:      strings.TrimSpace(req.Religion),
		BloodGroup:    req.BloodGroup,
		DateOfBirth:   dob,
		Address:       strings.TrimSpace(req.Address),
	})
}

func (s *StudentService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func parseOptionalDate(raw *string) (*time.Time, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*raw))
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
