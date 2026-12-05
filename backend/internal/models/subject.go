package models

import "time"

// Subject represents a subject assigned to a class and a teacher.
type Subject struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	ClassID      int64     `json:"class_id"`
	ClassName    string    `json:"class_name,omitempty"`
	ClassSection string    `json:"class_section,omitempty"`
	TeacherID    int64     `json:"teacher_id"`
	TeacherName  string    `json:"teacher_name,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// SubjectRequest represents create/update input for a subject.
type SubjectRequest struct {
	Name      string `json:"name" binding:"required,min=1,max=255"`
	ClassID   int64  `json:"class_id" binding:"required,gt=0"`
	TeacherID int64  `json:"teacher_id" binding:"required,gt=0"`
}
