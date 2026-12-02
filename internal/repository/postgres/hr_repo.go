package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DextaAfrica/Backend/internal/domain"
)

type HRRepository struct {
	pool *pgxpool.Pool
}

func NewHRRepository(pool *pgxpool.Pool) *HRRepository {
	return &HRRepository{pool: pool}
}

func (r *HRRepository) UpsertEmployee(ctx context.Context, emp *domain.HREmployee) error {
	q := `
		INSERT INTO hr_employees (
			employee_number, full_name, work_email, phone, department,
			job_title, employment_type, status, start_date, probation_end_date,
			confirmation_status, base_salary, allowances, annual_leave_balance, used_leave_days
		) VALUES (
			$1, $2, LOWER($3), $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15
		)
		ON CONFLICT (work_email) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			phone = EXCLUDED.phone,
			department = EXCLUDED.department,
			job_title = EXCLUDED.job_title,
			employment_type = EXCLUDED.employment_type,
			status = EXCLUDED.status,
			base_salary = EXCLUDED.base_salary,
			allowances = EXCLUDED.allowances,
			updated_at = now()
		RETURNING id, created_at
	`
	return r.pool.QueryRow(ctx, q,
		emp.EmployeeNumber, emp.FullName, emp.WorkEmail, emp.Phone, emp.Department,
		emp.JobTitle, emp.EmploymentType, emp.Status, emp.StartDate, emp.ProbationEndDate,
		emp.ConfirmationStatus, emp.BaseSalary, emp.Allowances, emp.AnnualLeaveBalance, emp.UsedLeaveDays,
	).Scan(&emp.ID, &emp.CreatedAt)
}

func (r *HRRepository) ListEmployees(ctx context.Context, department, status, search string) ([]domain.HREmployee, error) {
	var conds []string
	var args []any
	idx := 1

	if department != "" && department != "ALL" {
		conds = append(conds, fmt.Sprintf("department = $%d", idx))
		args = append(args, department)
		idx++
	}
	if status != "" && status != "ALL" {
		conds = append(conds, fmt.Sprintf("status = $%d", idx))
		args = append(args, status)
		idx++
	}
	if q := strings.TrimSpace(search); q != "" {
		like := "%" + q + "%"
		conds = append(conds, fmt.Sprintf("(full_name ILIKE $%d OR work_email ILIKE $%d OR employee_number ILIKE $%d)", idx, idx, idx))
		args = append(args, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	q := `
		SELECT id, employee_number, full_name, work_email, phone, department, job_title,
		       employment_type, status, start_date, probation_end_date, confirmation_status,
		       base_salary, allowances, annual_leave_balance, used_leave_days, created_at
		FROM hr_employees ` + where + ` ORDER BY created_at DESC LIMIT 300`

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("hr_repo: list employees: %w", err)
	}
	defer rows.Close()

	var list []domain.HREmployee
	for rows.Next() {
		var e domain.HREmployee
		if err := rows.Scan(
			&e.ID, &e.EmployeeNumber, &e.FullName, &e.WorkEmail, &e.Phone, &e.Department, &e.JobTitle,
			&e.EmploymentType, &e.Status, &e.StartDate, &e.ProbationEndDate, &e.ConfirmationStatus,
			&e.BaseSalary, &e.Allowances, &e.AnnualLeaveBalance, &e.UsedLeaveDays, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	if list == nil {
		list = []domain.HREmployee{}
	}
	return list, nil
}

func (r *HRRepository) GetAnalytics(ctx context.Context) (*domain.HRAnalytics, error) {
	out := &domain.HRAnalytics{
		ByDepartment:        []domain.DemographicCount{},
		AttendanceBreakdown: []domain.DemographicCount{},
		LeaveByCategory:     []domain.DemographicCount{},
		RecruitmentFunnel:   []domain.DemographicCount{},
		PayrollTrend:        []domain.PayrollTrendItem{},
	}

	_ = r.pool.QueryRow(ctx, `
		SELECT
			COUNT(*),
			COUNT(*) FILTER (WHERE status = 'ACTIVE'),
			COUNT(*) FILTER (WHERE status = 'PROBATION' AND (probation_end_date IS NULL OR probation_end_date <= now() + INTERVAL '14 days'))
		FROM hr_employees
	`).Scan(&out.TotalEmployees, &out.ActiveEmployees, &out.ProbationDueCount)

	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM hr_manpower_requisitions WHERE status IN ('PENDING_HR_REVIEW','PENDING_MANAGEMENT_APPROVAL','APPROVED_OPEN')`).Scan(&out.OpenRequisitions)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM hr_leave_requests WHERE status IN ('PENDING_MANAGER','MANAGER_RECOMMENDED','PENDING')`).Scan(&out.PendingLeaves)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM hr_disciplinary_cases WHERE status != 'CLOSED'`).Scan(&out.OpenDisciplinary)
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM hr_compliance_records WHERE status IN ('UPCOMING','OVERDUE')`).Scan(&out.UpcomingCompliance)

	deptRows, err := r.pool.Query(ctx, `SELECT department, COUNT(*) FROM hr_employees GROUP BY department ORDER BY COUNT(*) DESC`)
	if err == nil {
		defer deptRows.Close()
		for deptRows.Next() {
			var c domain.DemographicCount
			if deptRows.Scan(&c.Label, &c.Count) == nil {
				out.ByDepartment = append(out.ByDepartment, c)
			}
		}
	}

	attRows, err := r.pool.Query(ctx, `SELECT status, COUNT(*) FROM hr_attendance_records GROUP BY status ORDER BY COUNT(*) DESC`)
	if err == nil {
		defer attRows.Close()
		for attRows.Next() {
			var c domain.DemographicCount
			if attRows.Scan(&c.Label, &c.Count) == nil {
				out.AttendanceBreakdown = append(out.AttendanceBreakdown, c)
			}
		}
	}

	leaveRows, err := r.pool.Query(ctx, `SELECT leave_type, COUNT(*) FROM hr_leave_requests GROUP BY leave_type ORDER BY COUNT(*) DESC`)
	if err == nil {
		defer leaveRows.Close()
		for leaveRows.Next() {
			var c domain.DemographicCount
			if leaveRows.Scan(&c.Label, &c.Count) == nil {
				out.LeaveByCategory = append(out.LeaveByCategory, c)
			}
		}
	}

	recRows, err := r.pool.Query(ctx, `SELECT stage, COUNT(*) FROM hr_job_candidates GROUP BY stage ORDER BY COUNT(*) DESC`)
	if err == nil {
		defer recRows.Close()
		for recRows.Next() {
			var c domain.DemographicCount
			if recRows.Scan(&c.Label, &c.Count) == nil {
				out.RecruitmentFunnel = append(out.RecruitmentFunnel, c)
			}
		}
	}

	payRows, err := r.pool.Query(ctx, `SELECT period, total_gross, total_net, (total_paye + total_pension) FROM hr_payroll_runs ORDER BY period ASC LIMIT 6`)
	if err == nil {
		defer payRows.Close()
		for payRows.Next() {
			var p domain.PayrollTrendItem
			if payRows.Scan(&p.Period, &p.Gross, &p.Net, &p.Tax) == nil {
				out.PayrollTrend = append(out.PayrollTrend, p)
			}
		}
	}

	return out, nil
}

func (r *HRRepository) CreateRequisition(ctx context.Context, ref, dept, title string, headcount int, justification, requestedBy string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO hr_manpower_requisitions (reference, department, job_title, headcount, justification, requested_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, ref, dept, title, headcount, justification, requestedBy).Scan(&id)
	return id, err
}

func (r *HRRepository) LogAttendance(ctx context.Context, workEmail, date, status string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO hr_attendance_records (employee_id, date, clock_in_at, status)
		SELECT id, $2, now(), $3 FROM hr_employees WHERE LOWER(work_email) = LOWER($1)
		ON CONFLICT (employee_id, date) DO UPDATE SET status = EXCLUDED.status, updated_at = now()
	`, workEmail, date, status)
	return err
}

func (r *HRRepository) RecordCompliance(ctx context.Context, title, category string, dueDate time.Time, amount float64) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO hr_compliance_records (title, category, due_date, amount)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, title, category, dueDate, amount).Scan(&id)
	return id, err
}
