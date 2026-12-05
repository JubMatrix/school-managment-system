package services

import (
	"testing"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
)

func TestCalculateAttendancePercentage(t *testing.T) {
	cases := []struct {
		name     string
		present  int
		late     int
		total    int
		expected float64
	}{
		{name: "zero total days", present: 0, late: 0, total: 0, expected: 0},
		{name: "all present", present: 10, late: 0, total: 10, expected: 100},
		{name: "all absent", present: 0, late: 0, total: 10, expected: 0},
		{name: "present and late count as attended", present: 7, late: 1, total: 10, expected: 80},
		{name: "rounding to two decimals", present: 2, late: 0, total: 3, expected: 66.67},
		{name: "clamped when attended exceeds total", present: 5, late: 2, total: 5, expected: 100},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateAttendancePercentage(tc.present, tc.late, tc.total)
			if got != tc.expected {
				t.Fatalf("CalculateAttendancePercentage(%d, %d, %d) = %.2f, want %.2f",
					tc.present, tc.late, tc.total, got, tc.expected)
			}
		})
	}
}

func TestBuildAttendanceSummary(t *testing.T) {
	records := []models.AttendanceRecord{
		{Status: models.AttendancePresent},
		{Status: models.AttendancePresent},
		{Status: models.AttendanceLate},
		{Status: models.AttendanceAbsent},
		{Status: models.AttendanceAbsent},
		{Status: models.AttendancePresent},
	}

	summary := BuildAttendanceSummary(records)
	if summary.TotalDays != 6 {
		t.Fatalf("expected TotalDays=6, got %d", summary.TotalDays)
	}
	if summary.PresentDays != 3 || summary.LateDays != 1 || summary.AbsentDays != 2 {
		t.Fatalf("unexpected counts: %+v", summary)
	}
	if summary.AttendancePercentage != 66.67 {
		t.Fatalf("expected AttendancePercentage=66.67, got %.2f", summary.AttendancePercentage)
	}

	empty := BuildAttendanceSummary(nil)
	if empty.TotalDays != 0 || empty.AttendancePercentage != 0 {
		t.Fatalf("expected empty summary zeros, got %+v", empty)
	}
}
