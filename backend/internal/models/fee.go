package models

import "time"

const (
	FeePaid   = "paid"
	FeeUnpaid = "unpaid"
)

// Fee represents one fee record of a student.
type Fee struct {
	ID           int64      `json:"id"`
	StudentID    int64      `json:"student_id"`
	StudentName  string     `json:"student_name"`
	RollNo       string     `json:"roll_no"`
	ClassID      int64      `json:"class_id"`
	ClassName    string     `json:"class_name"`
	ClassSection string     `json:"class_section"`
	Title        string     `json:"title"`
	Amount       float64    `json:"amount"`
	DueDate      string     `json:"due_date"`
	Status       string     `json:"status"`
	PaidAt       *time.Time `json:"paid_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// FeeRequest represents create/update input for one student's fee.
type FeeRequest struct {
	StudentID int64   `json:"student_id" binding:"required,gt=0"`
	Title     string  `json:"title" binding:"required,min=2,max=255"`
	Amount    float64 `json:"amount" binding:"required,gt=0"`
	DueDate   string  `json:"due_date" binding:"required"`
}

// ClassFeeRequest creates the same fee for every student of a class.
type ClassFeeRequest struct {
	ClassID int64   `json:"class_id" binding:"required,gt=0"`
	Title   string  `json:"title" binding:"required,min=2,max=255"`
	Amount  float64 `json:"amount" binding:"required,gt=0"`
	DueDate string  `json:"due_date" binding:"required"`
}

// FeeStatusRequest marks a fee as paid or unpaid.
type FeeStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=paid unpaid"`
}

// FeeSummary adds up a list of fees.
type FeeSummary struct {
	TotalAmount  float64 `json:"total_amount"`
	PaidAmount   float64 `json:"paid_amount"`
	DueAmount    float64 `json:"due_amount"`
	UnpaidCount  int     `json:"unpaid_count"`
	OverdueCount int     `json:"overdue_count"`
}

// StudentFees is the fee page of one student.
type StudentFees struct {
	Summary FeeSummary `json:"summary"`
	Fees    []Fee      `json:"fees"`
}
