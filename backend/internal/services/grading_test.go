package services

import (
	"testing"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
)

func TestGradeForPercentage(t *testing.T) {
	cases := []struct {
		pct   float64
		grade string
		point float64
	}{
		{100, "A+", 5}, {80, "A+", 5}, {79.99, "A", 4}, {70, "A", 4}, {65, "A-", 3.5},
		{50, "B", 3}, {45, "C", 2}, {33, "D", 1}, {32.5, "F", 0}, {0, "F", 0},
	}
	for _, c := range cases {
		g, p := GradeForPercentage(c.pct)
		if g != c.grade || p != c.point {
			t.Errorf("GradeForPercentage(%v) = %s %.2f, want %s %.2f", c.pct, g, p, c.grade, c.point)
		}
	}
}

func TestSummarizeFailMakesGPAZero(t *testing.T) {
	subjects := []models.SubjectResult{
		SubjectLine(1, "Bangla", 90, 100),
		SubjectLine(2, "English", 20, 100),
	}
	total, full, pct, gpa, grade, passed := Summarize(subjects)
	if total != 110 || full != 200 || pct != 55 {
		t.Fatalf("unexpected totals %v %v %v", total, full, pct)
	}
	if passed || gpa != 0 || grade != "F" {
		t.Fatalf("expected fail with GPA 0, got passed=%v gpa=%v grade=%s", passed, gpa, grade)
	}
}

func TestSummarizeAverageGPA(t *testing.T) {
	subjects := []models.SubjectResult{
		SubjectLine(1, "Bangla", 85, 100),  // 5.00
		SubjectLine(2, "English", 72, 100), // 4.00
		SubjectLine(3, "Math", 61, 100),    // 3.50
	}
	_, _, _, gpa, grade, passed := Summarize(subjects)
	if !passed || gpa != 4.17 || grade != "A" {
		t.Fatalf("got passed=%v gpa=%v grade=%s", passed, gpa, grade)
	}
}

func TestSummarizeEmptyIsNotPassed(t *testing.T) {
	_, _, _, gpa, _, passed := Summarize(nil)
	if passed || gpa != 0 {
		t.Fatal("no subjects should not count as passed")
	}
}

func TestRankRows(t *testing.T) {
	rows := []models.ClassResultRow{
		{StudentID: 1, RollNo: "01", GPA: 4.5, Total: 500},
		{StudentID: 2, RollNo: "02", GPA: 5, Total: 560},
		{StudentID: 3, RollNo: "03", GPA: 4.5, Total: 520},
		{StudentID: 4, RollNo: "04", GPA: 4.5, Total: 520},
		{StudentID: 5, RollNo: "05", GPA: 0, Total: 300},
	}
	RankRows(rows)
	want := map[int64]int{2: 1, 3: 2, 4: 2, 1: 4, 5: 5}
	for _, r := range rows {
		if r.Position != want[r.StudentID] {
			t.Errorf("student %d position %d, want %d", r.StudentID, r.Position, want[r.StudentID])
		}
	}
}
