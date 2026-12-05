package services

import (
	"context"
	"strings"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
	"github.com/JubMatrix/school-managment-system/backend/internal/repository"
	"github.com/JubMatrix/school-managment-system/backend/internal/utils"
)

// ExamService handles exams, mark entry and result calculation.
type ExamService struct {
	repo        repository.ExamRepository
	classRepo   repository.ClassRepository
	studentRepo repository.StudentRepository
	subjectRepo repository.SubjectRepository
}

// NewExamService creates a new ExamService.
func NewExamService(
	repo repository.ExamRepository,
	classRepo repository.ClassRepository,
	studentRepo repository.StudentRepository,
	subjectRepo repository.SubjectRepository,
) *ExamService {
	return &ExamService{repo: repo, classRepo: classRepo, studentRepo: studentRepo, subjectRepo: subjectRepo}
}

func (s *ExamService) Create(ctx context.Context, req models.ExamRequest) (*models.Exam, error) {
	name, date, err := cleanExamRequest(req)
	if err != nil {
		return nil, err
	}
	return s.repo.Create(ctx, name, req.ClassID, date)
}

func (s *ExamService) Update(ctx context.Context, id int64, req models.ExamRequest) (*models.Exam, error) {
	name, date, err := cleanExamRequest(req)
	if err != nil {
		return nil, err
	}
	return s.repo.Update(ctx, id, name, req.ClassID, date)
}

func (s *ExamService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *ExamService) List(ctx context.Context, role string, userID int64, p utils.Pagination, classID int64) (utils.PaginatedData[models.Exam], error) {
	var teacherUserID int64
	switch role {
	case models.RoleAdmin:
	case models.RoleTeacher:
		teacherUserID = userID
	case models.RoleStudent:
		st, err := s.studentRepo.GetByUserID(ctx, userID)
		if err != nil {
			return utils.PaginatedData[models.Exam]{}, err
		}
		classID = st.ClassID
	default:
		return utils.PaginatedData[models.Exam]{}, ErrForbidden
	}

	items, total, err := s.repo.List(ctx, p, classID, teacherUserID)
	if err != nil {
		return utils.PaginatedData[models.Exam]{}, err
	}
	return utils.NewPaginatedData(items, total, p), nil
}

// SaveMarks stores marks for an exam. Teachers can only enter marks for subjects they teach.
func (s *ExamService) SaveMarks(ctx context.Context, role string, userID, examID int64, req models.SaveMarksRequest) error {
	exam, err := s.repo.GetByID(ctx, examID)
	if err != nil {
		return err
	}

	seen := make(map[[2]int64]struct{}, len(req.Marks))
	checked := map[int64]bool{}
	for _, m := range req.Marks {
		total := 100.0
		if m.TotalMarks != nil {
			total = *m.TotalMarks
		}
		if total <= 0 || total > 999 {
			return ErrInvalidInput
		}
		if m.MarksObtained > total {
			return repository.ErrMarksOverTotal
		}
		key := [2]int64{m.StudentID, m.SubjectID}
		if _, dup := seen[key]; dup {
			return ErrInvalidInput
		}
		seen[key] = struct{}{}

		switch role {
		case models.RoleAdmin:
		case models.RoleTeacher:
			owned, done := checked[m.SubjectID]
			if !done {
				owned, err = s.subjectRepo.IsSubjectOwnedByTeacherUser(ctx, m.SubjectID, userID)
				if err != nil {
					return err
				}
				checked[m.SubjectID] = owned
			}
			if !owned {
				return ErrForbidden
			}
		default:
			return ErrForbidden
		}
	}

	return s.repo.SaveMarks(ctx, exam, req.Marks)
}

// ClassSheet returns the ranked result of a class for one exam.
func (s *ExamService) ClassSheet(ctx context.Context, role string, userID, examID int64) (*models.ClassResultSheet, error) {
	exam, err := s.repo.GetByID(ctx, examID)
	if err != nil {
		return nil, err
	}
	if err := s.checkClassAccess(ctx, role, userID, exam.ClassID); err != nil {
		return nil, err
	}
	return s.buildClassSheet(ctx, exam)
}

// StudentResults returns all marksheets of a student, with role checks.
func (s *ExamService) StudentResults(ctx context.Context, role string, userID, studentID int64) (*models.StudentResults, error) {
	st, err := s.studentRepo.GetByID(ctx, studentID)
	if err != nil {
		return nil, err
	}
	switch role {
	case models.RoleAdmin:
	case models.RoleTeacher:
		if err := s.checkClassAccess(ctx, role, userID, st.ClassID); err != nil {
			return nil, err
		}
	case models.RoleStudent:
		if st.UserID != userID {
			return nil, ErrForbidden
		}
	default:
		return nil, ErrForbidden
	}
	return s.buildStudentResults(ctx, st)
}

// MyResults returns the logged-in student's marksheets.
func (s *ExamService) MyResults(ctx context.Context, userID int64) (*models.StudentResults, error) {
	st, err := s.studentRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.buildStudentResults(ctx, st)
}

// PublicResults is the "check result" box on the home page: marks only, no private details.
func (s *ExamService) PublicResults(ctx context.Context, rollNo string) ([]models.StudentResults, error) {
	rollNo = NormalizeRollNo(rollNo)
	if rollNo == "" {
		return nil, ErrInvalidInput
	}
	students, err := s.studentRepo.ListByRollNo(ctx, rollNo)
	if err != nil {
		return nil, err
	}
	out := []models.StudentResults{}
	for i := range students {
		if !students[i].IsActive {
			continue
		}
		res, err := s.buildStudentResults(ctx, &students[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *res)
	}
	if len(out) == 0 {
		return nil, repository.ErrStudentNotFound
	}
	return out, nil
}

// LatestSheets returns the newest result sheet of every class (used by dashboards).
func (s *ExamService) LatestSheets(ctx context.Context) ([]*models.ClassResultSheet, error) {
	ids, err := s.repo.LatestExamIDs(ctx)
	if err != nil {
		return nil, err
	}
	sheets := make([]*models.ClassResultSheet, 0, len(ids))
	for _, id := range ids {
		exam, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		sheet, err := s.buildClassSheet(ctx, exam)
		if err != nil {
			return nil, err
		}
		sheets = append(sheets, sheet)
	}
	return sheets, nil
}

func (s *ExamService) checkClassAccess(ctx context.Context, role string, userID, classID int64) error {
	switch role {
	case models.RoleAdmin:
		return nil
	case models.RoleTeacher:
		assigned, err := s.classRepo.IsTeacherAssignedToClass(ctx, userID, classID)
		if err != nil {
			return err
		}
		if !assigned {
			return ErrForbidden
		}
		return nil
	default:
		return ErrForbidden
	}
}

func (s *ExamService) buildClassSheet(ctx context.Context, exam *models.Exam) (*models.ClassResultSheet, error) {
	subjects, err := s.repo.ListSubjectsByClass(ctx, exam.ClassID)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.ListClassStudents(ctx, exam.ClassID)
	if err != nil {
		return nil, err
	}
	marks, err := s.repo.ListMarksByExam(ctx, exam.ID)
	if err != nil {
		return nil, err
	}

	byStudent := map[int64][]models.SubjectResult{}
	for _, m := range marks {
		byStudent[m.StudentID] = append(byStudent[m.StudentID], SubjectLine(m.SubjectID, m.SubjectName, m.MarksObtained, m.TotalMarks))
	}

	sheet := &models.ClassResultSheet{Exam: *exam, Subjects: subjects, Rows: []models.ClassResultRow{}}
	if sheet.Subjects == nil {
		sheet.Subjects = []models.Subject{}
	}
	gpaSum := 0.0
	for _, row := range rows {
		row.Subjects = byStudent[row.StudentID]
		if row.Subjects == nil {
			row.Subjects = []models.SubjectResult{}
		} else {
			sheet.Appeared++
		}
		row.Total, _, row.Percentage, row.GPA, row.Grade, row.Passed = Summarize(row.Subjects)
		if row.Passed {
			sheet.PassCount++
		}
		gpaSum += row.GPA
		sheet.Rows = append(sheet.Rows, row)
	}
	RankRows(sheet.Rows)
	if sheet.Appeared > 0 {
		sheet.PassRate = round2(float64(sheet.PassCount) * 100 / float64(sheet.Appeared))
		sheet.AverageGPA = round2(gpaSum / float64(sheet.Appeared))
	}
	return sheet, nil
}

func (s *ExamService) buildStudentResults(ctx context.Context, st *models.Student) (*models.StudentResults, error) {
	marks, err := s.repo.ListMarksByStudent(ctx, st.ID)
	if err != nil {
		return nil, err
	}

	out := &models.StudentResults{
		StudentID:    st.ID,
		StudentName:  st.Name,
		RollNo:       st.RollNo,
		ClassID:      st.ClassID,
		ClassName:    st.ClassName,
		ClassSection: st.ClassSection,
		Results:      []models.ExamResult{},
	}

	var current *models.ExamResult
	for _, m := range marks {
		if current == nil || current.ExamID != m.ExamID {
			out.Results = append(out.Results, models.ExamResult{ExamID: m.ExamID, Exam: m.ExamName, ExamDate: m.ExamDate})
			current = &out.Results[len(out.Results)-1]
		}
		current.Subjects = append(current.Subjects, SubjectLine(m.SubjectID, m.SubjectName, m.MarksObtained, m.TotalMarks))
	}

	for i := range out.Results {
		r := &out.Results[i]
		r.Total, r.FullMarks, r.Percentage, r.GPA, r.Grade, r.Passed = Summarize(r.Subjects)

		exam, err := s.repo.GetByID(ctx, r.ExamID)
		if err != nil {
			return nil, err
		}
		// the student may have moved class since, so only rank inside the exam's own class
		if exam.ClassID != st.ClassID {
			continue
		}
		sheet, err := s.buildClassSheet(ctx, exam)
		if err != nil {
			return nil, err
		}
		r.ClassSize = len(sheet.Rows)
		for _, row := range sheet.Rows {
			if row.StudentID == st.ID {
				r.Position = row.Position
				break
			}
		}
	}
	return out, nil
}

// NormalizeRollNo trims the roll and adds the missing first zero (90201 -> 090201).
func NormalizeRollNo(roll string) string {
	roll = strings.TrimSpace(roll)
	if len(roll) == 5 && isDigits(roll) {
		return "0" + roll
	}
	return roll
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

func cleanExamRequest(req models.ExamRequest) (string, time.Time, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", time.Time{}, ErrInvalidInput
	}
	date, err := time.Parse("2006-01-02", strings.TrimSpace(req.ExamDate))
	if err != nil {
		return "", time.Time{}, ErrInvalidInput
	}
	return name, date, nil
}
