package services

import (
	"context"
	"sort"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// DashboardService builds the role based overview pages.
type DashboardService struct {
	repo        repository.DashboardRepository
	siteRepo    repository.SiteRepository
	subjectRepo repository.SubjectRepository
	studentRepo repository.StudentRepository
	exams       *ExamService
	attendance  *AttendanceService
	fees        *FeeService
	notices     *NoticeService
}

// NewDashboardService creates a new DashboardService.
func NewDashboardService(
	repo repository.DashboardRepository,
	siteRepo repository.SiteRepository,
	subjectRepo repository.SubjectRepository,
	studentRepo repository.StudentRepository,
	exams *ExamService,
	attendance *AttendanceService,
	fees *FeeService,
	notices *NoticeService,
) *DashboardService {
	return &DashboardService{
		repo: repo, siteRepo: siteRepo, subjectRepo: subjectRepo, studentRepo: studentRepo,
		exams: exams, attendance: attendance, fees: fees, notices: notices,
	}
}

// Staff returns the overview for an admin (whole school) or a teacher (only their classes).
func (s *DashboardService) Staff(ctx context.Context, role string, userID int64) (*models.StaffDashboard, error) {
	if role != models.RoleAdmin && role != models.RoleTeacher {
		return nil, ErrForbidden
	}

	var classIDs []int64 // nil = every class
	out := &models.StaffDashboard{Role: role}
	if role == models.RoleTeacher {
		ids, err := s.repo.TeacherClassIDs(ctx, userID)
		if err != nil {
			return nil, err
		}
		classIDs = ids
		subjects, _, err := s.subjectRepo.ListByTeacherUserID(ctx, userID, utils.Pagination{Page: 1, Limit: 100}, 0)
		if err != nil {
			return nil, err
		}
		out.MySubjects = subjects
		if out.MySubjects == nil {
			out.MySubjects = []models.Subject{}
		}
	}

	counts, err := s.siteRepo.Counts(ctx)
	if err != nil {
		return nil, err
	}
	out.Counts = *counts

	sheets, err := s.exams.LatestSheets(ctx)
	if err != nil {
		return nil, err
	}
	if classIDs != nil {
		allowed := map[int64]bool{}
		for _, id := range classIDs {
			allowed[id] = true
		}
		filtered := sheets[:0]
		for _, sh := range sheets {
			if allowed[sh.Exam.ClassID] {
				filtered = append(filtered, sh)
			}
		}
		sheets = filtered
	}
	out.Results = BuildResultStats(sheets, 10)

	if out.Attendance, err = s.repo.RecentAttendance(ctx, classIDs, 7); err != nil {
		return nil, err
	}
	for i := range out.Attendance {
		d := &out.Attendance[i]
		d.Percentage = CalculateAttendancePercentage(int(d.Present), int(d.Late), int(d.Marked))
	}
	if out.BloodGroups, err = s.repo.BloodGroups(ctx, classIDs); err != nil {
		return nil, err
	}
	if out.StudentsPerClass, err = s.repo.StudentsPerClass(ctx, classIDs); err != nil {
		return nil, err
	}
	if role == models.RoleAdmin {
		if out.Fees, err = s.repo.FeeTotals(ctx); err != nil {
			return nil, err
		}
	}

	notices, err := s.notices.List(ctx, role, utils.Pagination{Page: 1, Limit: 5}, "")
	if err != nil {
		return nil, err
	}
	out.RecentNotices = notices.Items
	return out, nil
}

// Student returns the logged-in student's overview.
func (s *DashboardService) Student(ctx context.Context, userID int64) (*models.StudentDashboard, error) {
	st, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := &models.StudentDashboard{Student: *st, GPATrend: []models.GPAPoint{}}

	results, err := s.exams.MyResults(ctx, userID)
	if err != nil {
		return nil, err
	}
	if len(results.Results) > 0 {
		latest := results.Results[0]
		out.LatestResult = &latest
	}
	for i := len(results.Results) - 1; i >= 0; i-- {
		r := results.Results[i]
		out.GPATrend = append(out.GPATrend, models.GPAPoint{Exam: r.Exam, ExamDate: r.ExamDate, GPA: r.GPA})
	}

	report, err := s.attendance.GetMyReport(ctx, userID, "", "")
	if err != nil {
		return nil, err
	}
	out.Attendance = report.Summary

	fees, err := s.fees.ForStudent(ctx, models.RoleStudent, userID, 0)
	if err != nil {
		return nil, err
	}
	out.Fees = fees.Summary

	notices, err := s.notices.List(ctx, models.RoleStudent, utils.Pagination{Page: 1, Limit: 5}, "")
	if err != nil {
		return nil, err
	}
	out.RecentNotices = notices.Items
	return out, nil
}

// BuildResultStats sums up result sheets: pass rate, average GPA, grade counts, per class and the top students.
func BuildResultStats(sheets []*models.ClassResultSheet, topN int) models.ResultStats {
	stats := models.ResultStats{ByClass: []models.ClassResultSummary{}, TopStudents: []models.TopStudent{}}
	gradeCount := map[string]int64{}
	gpaSum := 0.0
	for _, sh := range sheets {
		stats.ByClass = append(stats.ByClass, models.ClassResultSummary{
			ClassID: sh.Exam.ClassID, ClassName: sh.Exam.ClassName, ClassSection: sh.Exam.ClassSection,
			ExamID: sh.Exam.ID, Exam: sh.Exam.Name, Appeared: sh.Appeared, PassRate: sh.PassRate, AverageGPA: sh.AverageGPA,
		})
		for _, row := range sh.Rows {
			if len(row.Subjects) == 0 {
				continue
			}
			stats.Appeared++
			gpaSum += row.GPA
			gradeCount[row.Grade]++
			if row.Passed {
				stats.Passed++
			}
			stats.TopStudents = append(stats.TopStudents, models.TopStudent{
				StudentID: row.StudentID, Name: row.StudentName, RollNo: row.RollNo,
				ClassName: sh.Exam.ClassName, ClassSection: sh.Exam.ClassSection, GPA: row.GPA, Total: row.Total,
			})
		}
	}
	if stats.Appeared > 0 {
		stats.PassRate = round2(float64(stats.Passed) * 100 / float64(stats.Appeared))
		stats.AverageGPA = round2(gpaSum / float64(stats.Appeared))
	}
	for _, g := range gradeScale {
		stats.GradeDistribution = append(stats.GradeDistribution, models.LabelCount{Label: g.grade, Count: gradeCount[g.grade]})
	}
	sort.SliceStable(stats.TopStudents, func(a, b int) bool {
		x, y := stats.TopStudents[a], stats.TopStudents[b]
		if x.GPA != y.GPA {
			return x.GPA > y.GPA
		}
		return x.Total > y.Total
	})
	if len(stats.TopStudents) > topN {
		stats.TopStudents = stats.TopStudents[:topN]
	}
	return stats
}
