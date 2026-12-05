package models

import "time"

const (
	AttendancePresent = "present"
	AttendanceAbsent  = "absent"
	AttendanceLate    = "late"
)

// AttendanceRecord represents a single student attendance entry for a date.
type AttendanceRecord struct {
	ID           int64     `json:"id"`
	StudentID    int64     `json:"student_id"`
	StudentName  string    `json:"student_name,omitempty"`
	RollNo       string    `json:"roll_no,omitempty"`
	ClassID      int64     `json:"class_id"`
	ClassName    string    `json:"class_name,omitempty"`
	ClassSection string    `json:"class_section,omitempty"`
	Date         string    `json:"date"`
	Status       string    `json:"status"`
	MarkedBy     int64     `json:"marked_by"`
	MarkedByName string    `json:"marked_by_name,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// AttendanceMarkItem represents one student's attendance status in a bulk mark request.
type AttendanceMarkItem struct {
	StudentID int64  `json:"student_id" binding:"required,gt=0"`
	Status    string `json:"status" binding:"required,oneof=present absent late"`
}

// MarkAttendanceRequest represents bulk daily attendance input for a class.
type MarkAttendanceRequest struct {
	ClassID int64                `json:"class_id" binding:"required,gt=0"`
	Date    string               `json:"date" binding:"required"`
	Records []AttendanceMarkItem `json:"records" binding:"required,min=1,dive"`
}

// AttendanceSummary holds aggregated attendance counts and percentage.
type AttendanceSummary struct {
	TotalDays            int     `json:"total_days"`
	PresentDays          int     `json:"present_days"`
	AbsentDays           int     `json:"absent_days"`
	LateDays             int     `json:"late_days"`
	AttendancePercentage float64 `json:"attendance_percentage"`
}

// StudentAttendanceReport represents attendance history and summary for one student.
type StudentAttendanceReport struct {
	StudentID   int64              `json:"student_id"`
	StudentName string             `json:"student_name"`
	RollNo      string             `json:"roll_no"`
	ClassID     int64              `json:"class_id"`
	From        string             `json:"from,omitempty"`
	To          string             `json:"to,omitempty"`
	Summary     AttendanceSummary  `json:"summary"`
	Records     []AttendanceRecord `json:"records"`
}

// ClassStudentAttendanceSummary holds per-student attendance totals in a class report.
type ClassStudentAttendanceSummary struct {
	StudentID            int64   `json:"student_id"`
	StudentName          string  `json:"student_name"`
	RollNo               string  `json:"roll_no"`
	TotalDays            int     `json:"total_days"`
	PresentDays          int     `json:"present_days"`
	AbsentDays           int     `json:"absent_days"`
	LateDays             int     `json:"late_days"`
	AttendancePercentage float64 `json:"attendance_percentage"`
}

// ClassAttendanceReport represents attendance summary across all students in a class.
type ClassAttendanceReport struct {
	ClassID      int64                           `json:"class_id"`
	ClassName    string                          `json:"class_name"`
	ClassSection string                          `json:"class_section"`
	From         string                          `json:"from,omitempty"`
	To           string                          `json:"to,omitempty"`
	Summary      AttendanceSummary               `json:"summary"`
	Students     []ClassStudentAttendanceSummary `json:"students"`
}
