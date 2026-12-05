package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

var ErrInvalidRollLogin = errors.New("invalid roll number or password")

// StudentAuthService logs students in with roll number + password.
type StudentAuthService struct {
	students       repository.StudentRepository
	users          repository.UserRepository
	jwtSecret      string
	jwtExpiryHours int
}

// NewStudentAuthService creates a new StudentAuthService.
func NewStudentAuthService(students repository.StudentRepository, users repository.UserRepository, jwtSecret string, jwtExpiryHours int) *StudentAuthService {
	return &StudentAuthService{students: students, users: users, jwtSecret: jwtSecret, jwtExpiryHours: jwtExpiryHours}
}

// Login checks every student with that roll (the same roll can exist in two classes) and
// signs in the one whose password matches.
func (s *StudentAuthService) Login(ctx context.Context, req models.StudentLoginRequest) (*models.LoginResponse, error) {
	roll := NormalizeRollNo(req.RollNo)
	if roll == "" {
		return nil, ErrInvalidRollLogin
	}
	students, err := s.students.ListByRollNo(ctx, roll)
	if err != nil {
		return nil, fmt.Errorf("student login lookup: %w", err)
	}

	for _, st := range students {
		user, err := s.users.FindByID(ctx, st.UserID)
		if err != nil {
			if errors.Is(err, repository.ErrUserNotFound) {
				continue
			}
			return nil, fmt.Errorf("student login user: %w", err)
		}
		if utils.CheckPassword(user.PasswordHash, req.Password) != nil {
			continue
		}
		if !user.IsActive {
			return nil, ErrAccountDisabled
		}
		token, err := utils.GenerateToken(user.ID, user.Email, user.Role, s.jwtSecret, s.jwtExpiryHours)
		if err != nil {
			return nil, fmt.Errorf("generate access token: %w", err)
		}
		return &models.LoginResponse{Token: token, User: user}, nil
	}
	return nil, ErrInvalidRollLogin
}
