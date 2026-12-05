package models

import "time"

// Teacher represents a teacher profile joined with its user record.
type Teacher struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	IsActive      bool      `json:"is_active"`
	Phone         string    `json:"phone"`
	Qualification string    `json:"qualification"`
	Designation   string    `json:"designation"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateTeacherRequest represents payload to create a teacher and linked user account.
type CreateTeacherRequest struct {
	Name          string `json:"name" binding:"required,min=2,max=255"`
	Email         string `json:"email" binding:"required,email,max=255"`
	Password      string `json:"password" binding:"required,min=8,max=72"`
	Phone         string `json:"phone" binding:"max=20"`
	Qualification string `json:"qualification" binding:"max=255"`
	Designation   string `json:"designation" binding:"max=100"`
}

// UpdateTeacherRequest represents payload to update a teacher and linked user account.
type UpdateTeacherRequest struct {
	Name          string `json:"name" binding:"required,min=2,max=255"`
	Email         string `json:"email" binding:"required,email,max=255"`
	IsActive      *bool  `json:"is_active"`
	Phone         string `json:"phone" binding:"max=20"`
	Qualification string `json:"qualification" binding:"max=255"`
	Designation   string `json:"designation" binding:"max=100"`
}
