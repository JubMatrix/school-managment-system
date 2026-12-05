package services

import (
	"math"
	"sort"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
)

// Bangladesh secondary school grading, used for every marksheet.
// 80+ A+ (5.00), 70+ A (4.00), 60+ A- (3.50), 50+ B (3.00), 40+ C (2.00), 33+ D (1.00), below 33 F (0.00).
var gradeScale = []struct {
	min   float64
	grade string
	point float64
}{
	{80, "A+", 5.00},
	{70, "A", 4.00},
	{60, "A-", 3.50},
	{50, "B", 3.00},
	{40, "C", 2.00},
	{33, "D", 1.00},
	{0, "F", 0.00},
}

// GradeForPercentage returns the letter grade and grade point for a subject percentage.
func GradeForPercentage(pct float64) (string, float64) {
	for _, g := range gradeScale {
		if pct >= g.min {
			return g.grade, g.point
		}
	}
	return "F", 0
}

// GradeForGPA turns a GPA back into a letter grade.
func GradeForGPA(gpa float64) string {
	switch {
	case gpa >= 5:
		return "A+"
	case gpa >= 4:
		return "A"
	case gpa >= 3.5:
		return "A-"
	case gpa >= 3:
		return "B"
	case gpa >= 2:
		return "C"
	case gpa >= 1:
		return "D"
	default:
		return "F"
	}
}

// SubjectLine grades one subject mark.
func SubjectLine(subjectID int64, subject string, obtained, total float64) models.SubjectResult {
	pct := 0.0
	if total > 0 {
		pct = obtained * 100 / total
	}
	grade, point := GradeForPercentage(pct)
	return models.SubjectResult{
		SubjectID:     subjectID,
		Subject:       subject,
		MarksObtained: obtained,
		TotalMarks:    total,
		Grade:         grade,
		Point:         point,
	}
}

// Summarize adds up total, percentage, GPA and pass/fail. One F in any subject makes the GPA 0.00.
func Summarize(subjects []models.SubjectResult) (total, full, pct, gpa float64, grade string, passed bool) {
	passed = len(subjects) > 0
	points := 0.0
	for _, s := range subjects {
		total += s.MarksObtained
		full += s.TotalMarks
		points += s.Point
		if s.Grade == "F" {
			passed = false
		}
	}
	if full > 0 {
		pct = round2(total * 100 / full)
	}
	if passed {
		gpa = round2(points / float64(len(subjects)))
	}
	return total, full, pct, gpa, GradeForGPA(gpa), passed
}

// RankRows sets the merit position: higher GPA first, then higher total marks.
// Students with the same GPA and total share a position.
func RankRows(rows []models.ClassResultRow) {
	sort.SliceStable(rows, func(a, b int) bool {
		if rows[a].GPA != rows[b].GPA {
			return rows[a].GPA > rows[b].GPA
		}
		if rows[a].Total != rows[b].Total {
			return rows[a].Total > rows[b].Total
		}
		return rows[a].RollNo < rows[b].RollNo
	})
	for i := range rows {
		if i > 0 && rows[i].GPA == rows[i-1].GPA && rows[i].Total == rows[i-1].Total {
			rows[i].Position = rows[i-1].Position
		} else {
			rows[i].Position = i + 1
		}
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
