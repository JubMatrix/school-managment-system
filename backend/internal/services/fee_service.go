package services

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// FeeService handles student fee records.
type FeeService struct {
	repo        repository.FeeRepository
	studentRepo repository.StudentRepository
}

// NewFeeService creates a new FeeService.
func NewFeeService(repo repository.FeeRepository, studentRepo repository.StudentRepository) *FeeService {
	return &FeeService{repo: repo, studentRepo: studentRepo}
}

// SummarizeFees adds up paid, due and overdue amounts. A fee is overdue when unpaid after its due date.
func SummarizeFees(fees []models.Fee, today time.Time) models.FeeSummary {
	var s models.FeeSummary
	day := today.Format("2006-01-02")
	for _, f := range fees {
		s.TotalAmount += f.Amount
		if f.Status == models.FeePaid {
			s.PaidAmount += f.Amount
			continue
		}
		s.DueAmount += f.Amount
		s.UnpaidCount++
		if f.DueDate < day {
			s.OverdueCount++
		}
	}
	s.TotalAmount = math.Round(s.TotalAmount*100) / 100
	s.PaidAmount = math.Round(s.PaidAmount*100) / 100
	s.DueAmount = math.Round(s.DueAmount*100) / 100
	return s
}

func (s *FeeService) Create(ctx context.Context, req models.FeeRequest) (*models.Fee, error) {
	title, due, err := cleanFee(req.Title, req.DueDate)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, req.StudentID, title, req.Amount, due)
}

// CreateForClass adds the same fee to every active student of a class and returns how many were created.
func (s *FeeService) CreateForClass(ctx context.Context, req models.ClassFeeRequest) (int64, error) {
	title, due, err := cleanFee(req.Title, req.DueDate)
	if err != nil {
		return 0, err
	}
	return s.repo.CreateForClass(ctx, req.ClassID, title, req.Amount, due)
}

func (s *FeeService) List(ctx context.Context, p utils.Pagination, f repository.FeeFilter) (utils.PaginatedData[models.Fee], error) {
	if f.Status != "" && f.Status != models.FeePaid && f.Status != models.FeeUnpaid {
		return utils.PaginatedData[models.Fee]{}, ErrInvalidInput
	}
	items, total, err := s.repo.List(ctx, p, f)
	if err != nil {
		return utils.PaginatedData[models.Fee]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *FeeService) ForStudent(ctx context.Context, role string, userID, studentID int64) (*models.StudentFees, error) {
	if role == models.RoleStudent {
		st, err := s.studentRepo.GetByUserID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if studentID != 0 && studentID != st.ID {
			return nil, ErrForbidden
		}
		studentID = st.ID
	} else if role != models.RoleAdmin {
		return nil, ErrForbidden
	}

	fees, err := s.repo.ListByStudent(ctx, studentID)
	if err != nil {
		return nil, err
	}
	if fees == nil {
		fees = []models.Fee{}
	}
	return &models.StudentFees{Summary: SummarizeFees(fees, time.Now()), Fees: fees}, nil
}

func (s *FeeService) Update(ctx context.Context, id int64, req models.FeeRequest) (*models.Fee, error) {
	title, due, err := cleanFee(req.Title, req.DueDate)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, req.StudentID, title, req.Amount, due)
}

func (s *FeeService) SetStatus(ctx context.Context, id int64, status string) (*models.Fee, error) {
	return s.repo.SetStatus(ctx, id, status)
}

func (s *FeeService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func cleanFee(title, dueDate string) (string, time.Time, error) {
	title = strings.TrimSpace(title)
	due, err := time.Parse("2006-01-02", strings.TrimSpace(dueDate))
	if title == "" || err != nil {
		return "", time.Time{}, ErrInvalidInput
	}
	return title, due, nil
}
