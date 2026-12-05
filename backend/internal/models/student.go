package models

import "time"

// Student represents a student profile joined with its user and class records.
type Student struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	IsActive      bool      `json:"is_active"`
	RollNo        string    `json:"roll_no"`
	ClassID       int64     `json:"class_id"`
	ClassName     string    `json:"class_name,omitempty"`
	ClassSection  string    `json:"class_section,omitempty"`
	GuardianName  string    `json:"guardian_name"`
	GuardianPhone string    `json:"guardian_phone"`
	DateOfBirth   *string   `json:"date_of_birth"`
	Address       string    `json:"address"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateStudentRequest represents payload to create a student and linked user account.
type CreateStudentRequest struct {
	Name          string  `json:"name" binding:"required,min=2,max=255"`
	Email         string  `json:"email" binding:"required,email,max=255"`
	Password      string  `json:"password" binding:"required,min=8,max=72"`
	RollNo        string  `json:"roll_no" binding:"required,min=1,max=50"`
	ClassID       int64   `json:"class_id" binding:"required,gt=0"`
	GuardianName  string  `json:"guardian_name" binding:"max=255"`
	GuardianPhone string  `json:"guardian_phone" binding:"max=20"`
	DateOfBirth   *string `json:"date_of_birth"`
	Address       string  `json:"address"`
}

// UpdateStudentRequest represents payload to update a student and linked user account.
type UpdateStudentRequest struct {
	Name          string  `json:"name" binding:"required,min=2,max=255"`
	Email         string  `json:"email" binding:"required,email,max=255"`
	IsActive      *bool   `json:"is_active"`
	RollNo        string  `json:"roll_no" binding:"required,min=1,max=50"`
	ClassID       int64   `json:"class_id" binding:"required,gt=0"`
	GuardianName  string  `json:"guardian_name" binding:"max=255"`
	GuardianPhone string  `json:"guardian_phone" binding:"max=20"`
	DateOfBirth   *string `json:"date_of_birth"`
	Address       string  `json:"address"`
}
