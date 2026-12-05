package services

import (
	"context"
	"strings"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// SiteService handles the public website and the admin inbox.
type SiteService struct {
	repo  repository.SiteRepository
	exams *ExamService
}

// NewSiteService creates a new SiteService.
func NewSiteService(repo repository.SiteRepository, exams *ExamService) *SiteService {
	return &SiteService{repo: repo, exams: exams}
}

func (s *SiteService) Overview(ctx context.Context) (*models.PublicOverview, error) {
	counts, err := s.repo.Counts(ctx)
	if err != nil {
		return nil, err
	}
	visitors, err := s.repo.Visitors(ctx)
	if err != nil {
		return nil, err
	}
	sheets, err := s.exams.LatestSheets(ctx)
	if err != nil {
		return nil, err
	}
	stats := BuildResultStats(sheets, 0)
	return &models.PublicOverview{
		Students: counts.Students, Teachers: counts.Teachers, Classes: counts.Classes,
		PassRate: stats.PassRate, AverageGPA: stats.AverageGPA, Visitors: visitors,
	}, nil
}

func (s *SiteService) Teachers(ctx context.Context) ([]models.PublicTeacher, error) {
	return s.repo.PublicTeachers(ctx)
}

func (s *SiteService) AddVisitor(ctx context.Context) (int64, error) {
	return s.repo.AddVisitor(ctx)
}

func (s *SiteService) CreateAdmission(ctx context.Context, req models.AdmissionRequest) (*models.AdmissionEnquiry, error) {
	trimAll(&req.StudentName, &req.ClassWanted, &req.GuardianName, &req.Phone, &req.Email, &req.Message)
	if req.StudentName == "" || req.GuardianName == "" || req.Phone == "" || req.ClassWanted == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.CreateAdmission(ctx, req)
}

func (s *SiteService) CreateMessage(ctx context.Context, req models.ContactRequest) (*models.ContactMessage, error) {
	trimAll(&req.Name, &req.Email, &req.Phone, &req.Subject, &req.Message)
	if req.Name == "" || req.Subject == "" || req.Message == "" {
		return nil, ErrInvalidInput
	}
	return s.repo.CreateMessage(ctx, req)
}

func (s *SiteService) Admissions(ctx context.Context, p utils.Pagination) (utils.PaginatedData[models.AdmissionEnquiry], error) {
	items, total, err := s.repo.ListAdmissions(ctx, p)
	if err != nil {
		return utils.PaginatedData[models.AdmissionEnquiry]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *SiteService) Messages(ctx context.Context, p utils.Pagination) (utils.PaginatedData[models.ContactMessage], error) {
	items, total, err := s.repo.ListMessages(ctx, p)
	if err != nil {
		return utils.PaginatedData[models.ContactMessage]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *SiteService) DeleteAdmission(ctx context.Context, id int64) error {
	return s.repo.DeleteAdmission(ctx, id)
}

func (s *SiteService) DeleteMessage(ctx context.Context, id int64) error {
	return s.repo.DeleteMessage(ctx, id)
}

func trimAll(fields ...*string) {
	for _, f := range fields {
		*f = strings.TrimSpace(*f)
	}
}
