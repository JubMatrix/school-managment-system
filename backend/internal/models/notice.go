package models

import "time"

const (
	AudienceAll      = "all"
	AudienceTeachers = "teachers"
	AudienceStudents = "students"
)

// Notice represents a notice board post.
type Notice struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	Audience      string    `json:"audience"`
	Category      string    `json:"category"`
	IsImportant   bool      `json:"is_important"`
	CreatedBy     int64     `json:"created_by"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// NoticeRequest represents create/update input for a notice.
type NoticeRequest struct {
	Title       string `json:"title" binding:"required,min=3,max=255"`
	Body        string `json:"body" binding:"required,min=3,max=5000"`
	Audience    string `json:"audience" binding:"required,oneof=all teachers students"`
	Category    string `json:"category" binding:"required,oneof=General Exam Holiday Admission Event"`
	IsImportant bool   `json:"is_important"`
}
