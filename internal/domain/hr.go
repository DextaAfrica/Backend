package domain

import (
	"context"
	"time"
)

type HREmployee struct {
	ID                 string
	EmployeeNumber     string
	FullName           string
	WorkEmail          string
	Phone              string
	Department         string
	JobTitle           string
	EmploymentType     string
	Status             string
	StartDate          time.Time
	ProbationEndDate   *time.Time
	ConfirmationStatus string
	BaseSalary         float64
	Allowances         float64
	AnnualLeaveBalance int
	UsedLeaveDays      int
	CreatedAt          time.Time
}

type HRAnalytics struct {
	TotalEmployees       int                `json:"totalEmployees"`
	ActiveEmployees      int                `json:"activeEmployees"`
	ProbationDueCount    int                `json:"probationDueCount"`
	OpenRequisitions     int                `json:"openRequisitions"`
	PendingLeaves        int                `json:"pendingLeaves"`
	PresentToday         int                `json:"presentToday"`
	LateToday            int                `json:"lateToday"`
	OpenDisciplinary     int                `json:"openDisciplinary"`
	UpcomingCompliance   int                `json:"upcomingCompliance"`
	ByDepartment         []DemographicCount `json:"byDepartment"`
	AttendanceBreakdown  []DemographicCount `json:"attendanceBreakdown"`
	LeaveByCategory      []DemographicCount `json:"leaveByCategory"`
	RecruitmentFunnel    []DemographicCount `json:"recruitmentFunnel"`
	PayrollTrend         []PayrollTrendItem `json:"payrollTrend"`
}

type PayrollTrendItem struct {
	Period string  `json:"period"`
	Gross  float64 `json:"gross"`
	Net    float64 `json:"net"`
	Tax    float64 `json:"tax"`
}

type HRRepository interface {
	UpsertEmployee(ctx context.Context, emp *HREmployee) error
	ListEmployees(ctx context.Context, department, status, search string) ([]HREmployee, error)
	GetAnalytics(ctx context.Context) (*HRAnalytics, error)
	CreateRequisition(ctx context.Context, ref, dept, title string, headcount int, justification, requestedBy string) (string, error)
	LogAttendance(ctx context.Context, workEmail, date, status string) error
	RecordCompliance(ctx context.Context, title, category string, dueDate time.Time, amount float64) (string, error)
}
