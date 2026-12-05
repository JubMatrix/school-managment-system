package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

type mockUserRepo struct {
	byID    map[int64]*models.User
	byEmail map[string]*models.User
	nextID  int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		byID:    make(map[int64]*models.User),
		byEmail: make(map[string]*models.User),
		nextID:  1,
	}
}

func (m *mockUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	u, ok := m.byEmail[email]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockUserRepo) FindByID(_ context.Context, id int64) (*models.User, error) {
	u, ok := m.byID[id]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	cp := *u
	return &cp, nil
}

func (m *mockUserRepo) Create(_ context.Context, user *models.User) (*models.User, error) {
	if _, exists := m.byEmail[user.Email]; exists {
		return nil, repository.ErrEmailExists
	}
	now := time.Now()
	created := *user
	created.ID = m.nextID
	created.CreatedAt = now
	created.UpdatedAt = now
	m.nextID++
	m.byID[created.ID] = &created
	m.byEmail[created.Email] = &created
	cp := created
	return &cp, nil
}

func (m *mockUserRepo) UpdatePassword(_ context.Context, userID int64, passwordHash string) error {
	u, ok := m.byID[userID]
	if !ok {
		return repository.ErrUserNotFound
	}
	u.PasswordHash = passwordHash
	u.UpdatedAt = time.Now()
	return nil
}

func TestAuthService_Login(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewAuthService(repo, "unit-test-secret", 24)

	hash, err := utils.HashPassword("Admin@123456")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	_, err = repo.Create(context.Background(), &models.User{
		Name:         "Admin",
		Email:        "admin@school.com",
		PasswordHash: hash,
		Role:         models.RoleAdmin,
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("seed mock user: %v", err)
	}

	resp, err := svc.Login(context.Background(), models.LoginRequest{
		Email:    "  ADMIN@school.com ",
		Password: "Admin@123456",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if resp.Token == "" || resp.User.Email != "admin@school.com" {
		t.Fatalf("unexpected login response: %+v", resp)
	}

	_, err = svc.Login(context.Background(), models.LoginRequest{
		Email:    "admin@school.com",
		Password: "wrong",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	_, err = svc.Login(context.Background(), models.LoginRequest{
		Email:    "missing@school.com",
		Password: "Admin@123456",
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for unknown email, got %v", err)
	}

	inactiveHash, _ := utils.HashPassword("Pass12345")
	_, _ = repo.Create(context.Background(), &models.User{
		Name:         "Inactive",
		Email:        "inactive@school.com",
		PasswordHash: inactiveHash,
		Role:         models.RoleStudent,
		IsActive:     false,
	})
	_, err = svc.Login(context.Background(), models.LoginRequest{
		Email:    "inactive@school.com",
		Password: "Pass12345",
	})
	if !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("expected ErrAccountDisabled, got %v", err)
	}
}

func TestAuthService_RegisterGetMeAndChangePassword(t *testing.T) {
	repo := newMockUserRepo()
	svc := NewAuthService(repo, "unit-test-secret", 24)
	ctx := context.Background()

	if _, err := svc.Register(ctx, models.RegisterRequest{
		Name:     "Bad Role",
		Email:    "bad@school.com",
		Password: "Password123",
		Role:     "principal",
	}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected ErrInvalidRole, got %v", err)
	}

	created, err := svc.Register(ctx, models.RegisterRequest{
		Name:     "Jane Teacher",
		Email:    "Jane@School.com",
		Password: "Password123",
		Role:     models.RoleTeacher,
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if created.Email != "jane@school.com" || created.Role != models.RoleTeacher {
		t.Fatalf("unexpected registered user: %+v", created)
	}

	if _, err := svc.Register(ctx, models.RegisterRequest{
		Name:     "Dup Teacher",
		Email:    "jane@school.com",
		Password: "Password123",
		Role:     models.RoleTeacher,
	}); !errors.Is(err, repository.ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}

	me, err := svc.GetMe(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetMe failed: %v", err)
	}
	if me.ID != created.ID {
		t.Fatalf("expected user ID %d, got %d", created.ID, me.ID)
	}

	if err := svc.ChangePassword(ctx, created.ID, models.ChangePasswordRequest{
		CurrentPassword: "Password123",
		NewPassword:     "Password123",
	}); !errors.Is(err, ErrSamePassword) {
		t.Fatalf("expected ErrSamePassword, got %v", err)
	}

	if err := svc.ChangePassword(ctx, created.ID, models.ChangePasswordRequest{
		CurrentPassword: "WrongPassword",
		NewPassword:     "NewPassword123",
	}); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("expected ErrWrongPassword, got %v", err)
	}

	if err := svc.ChangePassword(ctx, created.ID, models.ChangePasswordRequest{
		CurrentPassword: "Password123",
		NewPassword:     "NewPassword123",
	}); err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}

	if _, err := svc.Login(ctx, models.LoginRequest{
		Email:    "jane@school.com",
		Password: "NewPassword123",
	}); err != nil {
		t.Fatalf("Login with new password failed: %v", err)
	}
}
