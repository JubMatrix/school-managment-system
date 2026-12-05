package services

import (
	"testing"
	"time"

	"github.com/JubMatrix/school-managment-system/backend/internal/models"
)

func TestSummarizeFees(t *testing.T) {
	today := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	fees := []models.Fee{
		{Amount: 800, Status: models.FeePaid, DueDate: "2026-11-10"},
		{Amount: 800, Status: models.FeeUnpaid, DueDate: "2026-12-01"}, // overdue
		{Amount: 250.5, Status: models.FeeUnpaid, DueDate: "2026-12-20"},
	}
	s := SummarizeFees(fees, today)
	if s.TotalAmount != 1850.5 || s.PaidAmount != 800 || s.DueAmount != 1050.5 {
		t.Fatalf("wrong amounts: %+v", s)
	}
	if s.UnpaidCount != 2 || s.OverdueCount != 1 {
		t.Fatalf("wrong counts: %+v", s)
	}
}

func TestNormalizeRollNo(t *testing.T) {
	cases := map[string]string{"90201": "090201", " 090201 ": "090201", "100105": "100105", "A12": "A12"}
	for in, want := range cases {
		if got := NormalizeRollNo(in); got != want {
			t.Errorf("NormalizeRollNo(%q) = %q, want %q", in, got, want)
		}
	}
}
