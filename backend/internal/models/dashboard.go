package models

// LabelCount is one bar of a simple chart.
type LabelCount struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// ClassResultSummary is one class's newest exam result in short.
type ClassResultSummary struct {
	ClassID      int64   `json:"class_id"`
	ClassName    string  `json:"class_name"`
	ClassSection string  `json:"class_section"`
	ExamID       int64   `json:"exam_id"`
	Exam         string  `json:"exam"`
	Appeared     int     `json:"appeared"`
	PassRate     float64 `json:"pass_rate"`
	AverageGPA   float64 `json:"average_gpa"`
}

// TopStudent is a merit list entry.
type TopStudent struct {
	StudentID    int64   `json:"student_id"`
	Name         string  `json:"name"`
	RollNo       string  `json:"roll_no"`
	ClassName    string  `json:"class_name"`
	ClassSection string  `json:"class_section"`
	GPA          float64 `json:"gpa"`
	Total        float64 `json:"total"`
}

// ResultStats sums up the newest exam of every class.
type ResultStats struct {
	Appeared          int                  `json:"appeared"`
	Passed            int                  `json:"passed"`
	PassRate          float64              `json:"pass_rate"`
	AverageGPA        float64              `json:"average_gpa"`
	GradeDistribution []LabelCount         `json:"grade_distribution"`
	ByClass           []ClassResultSummary `json:"by_class"`
	TopStudents       []TopStudent         `json:"top_students"`
}

// DayAttendance is the attendance of one day.
type DayAttendance struct {
	Date       string  `json:"date"`
	Present    int64   `json:"present"`
	Late       int64   `json:"late"`
	Absent     int64   `json:"absent"`
	Marked     int64   `json:"marked"`
	Percentage float64 `json:"percentage"`
}

// FeeTotals sums up every fee record.
type FeeTotals struct {
	PaidAmount   float64 `json:"paid_amount"`
	DueAmount    float64 `json:"due_amount"`
	UnpaidCount  int64   `json:"unpaid_count"`
	OverdueCount int64   `json:"overdue_count"`
}

// StaffDashboard is the overview page for admins and teachers.
type StaffDashboard struct {
	Role             string          `json:"role"`
	Counts           SchoolCounts    `json:"counts"`
	Results          ResultStats     `json:"results"`
	Attendance       []DayAttendance `json:"attendance"`
	BloodGroups      []LabelCount    `json:"blood_groups"`
	StudentsPerClass []LabelCount    `json:"students_per_class"`
	Fees             *FeeTotals      `json:"fees,omitempty"`
	MySubjects       []Subject       `json:"my_subjects,omitempty"`
	RecentNotices    []Notice        `json:"recent_notices"`
}

// GPAPoint is one exam on a student's GPA progress chart.
type GPAPoint struct {
	Exam     string  `json:"exam"`
	ExamDate string  `json:"exam_date"`
	GPA      float64 `json:"gpa"`
}

// StudentDashboard is the overview page for a student.
type StudentDashboard struct {
	Student       Student           `json:"student"`
	LatestResult  *ExamResult       `json:"latest_result"`
	GPATrend      []GPAPoint        `json:"gpa_trend"`
	Attendance    AttendanceSummary `json:"attendance"`
	Fees          FeeSummary        `json:"fees"`
	RecentNotices []Notice          `json:"recent_notices"`
}
