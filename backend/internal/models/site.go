package models

import "time"

// AdmissionEnquiry is an admission form sent from the home page.
type AdmissionEnquiry struct {
	ID           int64     `json:"id"`
	StudentName  string    `json:"student_name"`
	ClassWanted  string    `json:"class_wanted"`
	GuardianName string    `json:"guardian_name"`
	Phone        string    `json:"phone"`
	Email        string    `json:"email"`
	Message      string    `json:"message"`
	CreatedAt    time.Time `json:"created_at"`
}

// AdmissionRequest is the admission form input.
type AdmissionRequest struct {
	StudentName  string `json:"student_name" binding:"required,min=2,max=255"`
	ClassWanted  string `json:"class_wanted" binding:"required,max=20"`
	GuardianName string `json:"guardian_name" binding:"required,min=2,max=255"`
	Phone        string `json:"phone" binding:"required,min=6,max=20"`
	Email        string `json:"email" binding:"omitempty,email,max=255"`
	Message      string `json:"message" binding:"max=2000"`
}

// ContactMessage is a contact form message sent from the home page.
type ContactMessage struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Subject   string    `json:"subject"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// ContactRequest is the contact form input.
type ContactRequest struct {
	Name    string `json:"name" binding:"required,min=2,max=255"`
	Email   string `json:"email" binding:"omitempty,email,max=255"`
	Phone   string `json:"phone" binding:"max=20"`
	Subject string `json:"subject" binding:"required,min=2,max=255"`
	Message string `json:"message" binding:"required,min=5,max=3000"`
}

// PublicTeacher is the safe teacher info shown on the home page (no email or phone).
type PublicTeacher struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	Designation   string   `json:"designation"`
	Qualification string   `json:"qualification"`
	Subjects      []string `json:"subjects"`
}

// SchoolCounts holds headline numbers for the home page and dashboards.
type SchoolCounts struct {
	Students    int64 `json:"students"`
	Teachers    int64 `json:"teachers"`
	Classes     int64 `json:"classes"`
	Subjects    int64 `json:"subjects"`
	Notices     int64 `json:"notices"`
	Admissions  int64 `json:"admissions"`
	Messages    int64 `json:"messages"`
	Exams       int64 `json:"exams"`
	MaleCount   int64 `json:"male"`
	FemaleCount int64 `json:"female"`
}

// PublicOverview is the live numbers block on the home page.
type PublicOverview struct {
	Students   int64   `json:"students"`
	Teachers   int64   `json:"teachers"`
	Classes    int64   `json:"classes"`
	PassRate   float64 `json:"pass_rate"`
	AverageGPA float64 `json:"average_gpa"`
	Visitors   int64   `json:"visitors"`
}
