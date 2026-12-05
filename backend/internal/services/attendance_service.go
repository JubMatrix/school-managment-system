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

// AttendanceService handles attendance marking and reporting logic.
type AttendanceService struct {
	repo        repository.AttendanceRepository
	classRepo   repository.ClassRepository
	studentRepo repository.StudentRepository
}

// NewAttendanceService creates a new AttendanceService.
func NewAttendanceService(
	repo repository.AttendanceRepository,
	classRepo repository.ClassRepository,
	studentRepo repository.StudentRepository,
) *AttendanceService {
	return &AttendanceService{
		repo:        repo,
		classRepo:   classRepo,
		studentRepo: studentRepo,
	}
}

// CalculateAttendancePercentage computes attendance percentage ((present + late) / total * 100), rounded to 2 decimals.
func CalculateAttendancePercentage(present, late, total int) float64 {
	if total <= 0 {
		return 0
	}
	attended := present + late
	if attended < 0 {
		attended = 0
	}
	if attended > total {
		attended = total
	}
	pct := (float64(attended) / float64(total)) * 100
	return math.Round(pct*100) / 100
}

// BuildAttendanceSummary summarizes a slice of attendance records.
func BuildAttendanceSummary(records []models.AttendanceRecord) models.AttendanceSummary {
	var summary models.AttendanceSummary
	summary.TotalDays = len(records)
	for _, r := range records {
		switch r.Status {
		case models.AttendancePresent:
			summary.PresentDays++
		case models.AttendanceAbsent:
			summary.AbsentDays++
		case models.AttendanceLate:
			summary.LateDays++
		}
	}
	summary.AttendancePercentage = CalculateAttendancePercentage(summary.PresentDays, summary.LateDays, summary.TotalDays)
	return summary
}

func (s *AttendanceService) MarkBulk(ctx context.Context, role string, userID int64, req models.MarkAttendanceRequest) ([]models.AttendanceRecord, error) {
	if role == models.RoleTeacher {
		assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, req.ClassID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbidden
		}
	} else if role != models.RoleAdmin {
		return nil, ErrForbidden
	}

	parsedDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.Date))
	if err != nil {
		return nil, ErrInvalidInput
	}

	seen := make(map[int64]struct{}, len(req.Records))
	for _, item := range req.Records {
		if _, dup := seen[item.StudentID]; dup {
			return nil, ErrInvalidInput
		}
		seen[item.StudentID] = struct{}{}
	}

	return s.repo.BulkUpsert(ctx, req.ClassID, parsedDate, userID, req.Records)
}

func (s *AttendanceService) List(ctx context.Context, role string, userID, classID, studentID int64, dateStr string, p utils.Pagination) (utils.PaginatedData[models.AttendanceRecord], error) {
	parsedDate, err := parseOptionalDateString(dateStr)
	if err != nil {
		return utils.PaginatedData[models.AttendanceRecord]{}, ErrInvalidInput
	}

	var teacherUserID int64
	switch role {
	case models.RoleAdmin:
		// Unrestricted
	case models.RoleTeacher:
		teacherUserID = userID
		if classID > 0 {
			assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, classID)
			if err != nil {
				return utils.PaginatedData[models.AttendanceRecord]{}, err
			}
			if !assigned {
				return utils.PaginatedData[models.AttendanceRecord]{}, ErrForbidden
			}
		}
		if studentID > 0 {
			st, err := s.studentRepo.GetByID(ctx, studentID)
			if err != nil {
				return utils.PaginatedData[models.AttendanceRecord]{}, err
			}
			assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, st.ClassID)
			if err != nil {
				return utils.PaginatedData[models.AttendanceRecord]{}, err
			}
			if !assigned {
				return utils.PaginatedData[models.AttendanceRecord]{}, ErrForbidden
			}
		}
	case models.RoleStudent:
		st, err := s.studentRepo.GetByUserID(ctx, userID)
		if err != nil {
			return utils.PaginatedData[models.AttendanceRecord]{}, err
		}
		if studentID > 0 && studentID != st.ID {
			return utils.PaginatedData[models.AttendanceRecord]{}, ErrForbidden
		}
		if classID > 0 && classID != st.ClassID {
			return utils.PaginatedData[models.AttendanceRecord]{}, ErrForbidden
		}
		studentID = st.ID
	default:
		return utils.PaginatedData[models.AttendanceRecord]{}, ErrForbidden
	}

	items, total, err := s.repo.List(ctx, teacherUserID, classID, studentID, parsedDate, p)
	if err != nil {
		return utils.PaginatedData[models.AttendanceRecord]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

func (s *AttendanceService) GetStudentReport(ctx context.Context, role string, userID, studentID int64, fromStr, toStr string) (*models.StudentAttendanceReport, error) {
	from, to, err := parseDateRange(fromStr, toStr)
	if err != nil {
		return nil, ErrInvalidInput
	}

	st, err := s.studentRepo.GetByID(ctx, studentID)
	if err != nil {
		return nil, err
	}

	switch role {
	case models.RoleAdmin:
	case models.RoleTeacher:
		assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, st.ClassID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbidden
		}
	case models.RoleStudent:
		if st.UserID != userID {
			return nil, ErrForbidden
		}
	default:
		return nil, ErrForbidden
	}

	return s.buildStudentReport(ctx, st, fromStr, toStr, from, to)
}

func (s *AttendanceService) GetMyReport(ctx context.Context, userID int64, fromStr, toStr string) (*models.StudentAttendanceReport, error) {
	from, to, err := parseDateRange(fromStr, toStr)
	if err != nil {
		return nil, ErrInvalidInput
	}

	st, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return s.buildStudentReport(ctx, st, fromStr, toStr, from, to)
}

func (s *AttendanceService) GetClassReport(ctx context.Context, role string, userID, classID int64, fromStr, toStr string) (*models.ClassAttendanceReport, error) {
	from, to, err := parseDateRange(fromStr, toStr)
	if err != nil {
		return nil, ErrInvalidInput
	}

	if role == models.RoleTeacher {
		assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, classID)
		if err != nil {
			return nil, err
		}
		if !assigned {
			return nil, ErrForbidden
		}
	} else if role != models.RoleAdmin {
		return nil, ErrForbidden
	}

	cls, err := s.classRepo.GetByID(ctx, classID)
	if err != nil {
		return nil, err
	}

	students, err := s.repo.GetClassStudentCounts(ctx, classID, from, to)
	if err != nil {
		return nil, err
	}
	if students == nil {
		students = []models.ClassStudentAttendanceSummary{}
	}

	var overall models.AttendanceSummary
	for i := range students {
		students[i].AttendancePercentage = CalculateAttendancePercentage(
			students[i].PresentDays,
			students[i].LateDays,
			students[i].TotalDays,
		)
		overall.TotalDays += students[i].TotalDays
		overall.PresentDays += students[i].PresentDays
		overall.AbsentDays += students[i].AbsentDays
		overall.LateDays += students[i].LateDays
	}
	overall.AttendancePercentage = CalculateAttendancePercentage(overall.PresentDays, overall.LateDays, overall.TotalDays)

	return &models.ClassAttendanceReport{
		ClassID:      cls.ID,
		ClassName:    cls.Name,
		ClassSection: cls.Section,
		From:         strings.TrimSpace(fromStr),
		To:           strings.TrimSpace(toStr),
		Summary:      overall,
		Students:     students,
	}, nil
}

func (s *AttendanceService) buildStudentReport(ctx context.Context, st *models.Student, fromStr, toStr string, from, to *time.Time) (*models.StudentAttendanceReport, error) {
	records, err := s.repo.ListByStudent(ctx, st.ID, from, to)
	if err != nil {
		return nil, err
	}
	if records == nil {
		records = []models.AttendanceRecord{}
	}

	return &models.StudentAttendanceReport{
		StudentID:   st.ID,
		StudentName: st.Name,
		RollNo:      st.RollNo,
		ClassID:     st.ClassID,
		From:        strings.TrimSpace(fromStr),
		To:          strings.TrimSpace(toStr),
		Summary:     BuildAttendanceSummary(records),
		Records:     records,
	}, nil
}

func parseOptionalDateString(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func parseDateRange(fromStr, toStr string) (*time.Time, *time.Time, error) {
	from, err := parseOptionalDateString(fromStr)
	if err != nil {
		return nil, nil, err
	}
	to, err := parseOptionalDateString(toStr)
	if err != nil {
		return nil, nil, err
	}
	if from != nil && to != nil && from.After(*to) {
		return nil, nil, ErrInvalidInput
	}
	return from, to, nil
}
