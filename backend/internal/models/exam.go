package models

import "time"

// Exam represents one exam held for a class.
type Exam struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	ClassID      int64     `json:"class_id"`
	ClassName    string    `json:"class_name,omitempty"`
	ClassSection string    `json:"class_section,omitempty"`
	ExamDate     string    `json:"exam_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ExamRequest represents create/update input for an exam.
type ExamRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=255"`
	ClassID  int64  `json:"class_id" binding:"required,gt=0"`
	ExamDate string `json:"exam_date" binding:"required"`
}

// MarkEntry is one subject mark of one student in a save-marks request.
type MarkEntry struct {
	StudentID     int64    `json:"student_id" binding:"required,gt=0"`
	SubjectID     int64    `json:"subject_id" binding:"required,gt=0"`
	MarksObtained float64  `json:"marks_obtained" binding:"gte=0"`
	TotalMarks    *float64 `json:"total_marks"`
}

// SaveMarksRequest saves (insert or update) many marks of one exam at once.
type SaveMarksRequest struct {
	Marks []MarkEntry `json:"marks" binding:"required,min=1,dive"`
}

// MarkRow is a stored mark joined with its subject and exam.
type MarkRow struct {
	ExamID        int64   `json:"exam_id"`
	ExamName      string  `json:"exam_name"`
	ExamDate      string  `json:"exam_date"`
	StudentID     int64   `json:"student_id"`
	SubjectID     int64   `json:"subject_id"`
	SubjectName   string  `json:"subject_name"`
	MarksObtained float64 `json:"marks_obtained"`
	TotalMarks    float64 `json:"total_marks"`
}

// SubjectResult is one line of a marksheet.
type SubjectResult struct {
	SubjectID     int64   `json:"subject_id"`
	Subject       string  `json:"subject"`
	MarksObtained float64 `json:"marks_obtained"`
	TotalMarks    float64 `json:"total_marks"`
	Grade         string  `json:"grade"`
	Point         float64 `json:"point"`
}

// ExamResult is a full marksheet of one student for one exam.
type ExamResult struct {
	ExamID     int64           `json:"exam_id"`
	Exam       string          `json:"exam"`
	ExamDate   string          `json:"exam_date"`
	Subjects   []SubjectResult `json:"subjects"`
	Total      float64         `json:"total"`
	FullMarks  float64         `json:"full_marks"`
	Percentage float64         `json:"percentage"`
	GPA        float64         `json:"gpa"`
	Grade      string          `json:"grade"`
	Passed     bool            `json:"passed"`
	Position   int             `json:"position"`
	ClassSize  int             `json:"class_size"`
}

// StudentResults holds every marksheet of one student, newest exam first.
type StudentResults struct {
	StudentID    int64        `json:"student_id"`
	StudentName  string       `json:"student_name"`
	RollNo       string       `json:"roll_no"`
	ClassID      int64        `json:"class_id"`
	ClassName    string       `json:"class_name"`
	ClassSection string       `json:"class_section"`
	Results      []ExamResult `json:"results"`
}

// ClassResultRow is one student's line in a class result sheet.
type ClassResultRow struct {
	StudentID   int64           `json:"student_id"`
	StudentName string          `json:"student_name"`
	RollNo      string          `json:"roll_no"`
	Subjects    []SubjectResult `json:"subjects"`
	Total       float64         `json:"total"`
	Percentage  float64         `json:"percentage"`
	GPA         float64         `json:"gpa"`
	Grade       string          `json:"grade"`
	Passed      bool            `json:"passed"`
	Position    int             `json:"position"`
}

// ClassResultSheet is the ranked result of a whole class for one exam.
type ClassResultSheet struct {
	Exam       Exam             `json:"exam"`
	Subjects   []Subject        `json:"subjects"`
	Rows       []ClassResultRow `json:"rows"`
	Appeared   int              `json:"appeared"`
	PassCount  int              `json:"pass_count"`
	PassRate   float64          `json:"pass_rate"`
	AverageGPA float64          `json:"average_gpa"`
}
