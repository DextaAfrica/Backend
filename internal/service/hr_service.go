package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/domain"
)

type HRService struct {
	repo domain.HRRepository
}

func NewHRService(repo domain.HRRepository) *HRService {
	return &HRService{repo: repo}
}

func (s *HRService) SyncEmployee(ctx context.Context, emp *domain.HREmployee) (*domain.HREmployee, error) {
	emp.FullName = strings.TrimSpace(emp.FullName)
	emp.WorkEmail = strings.TrimSpace(strings.ToLower(emp.WorkEmail))
	if emp.FullName == "" || emp.WorkEmail == "" {
		return nil, apperror.Validation("fullName and workEmail are required", map[string]string{
			"workEmail": "Employee full name and work email are required",
		})
	}
	if emp.StartDate.IsZero() {
		emp.StartDate = time.Now()
	}
	if emp.Status == "" {
		emp.Status = "ACTIVE"
	}
	if emp.EmploymentType == "" {
		emp.EmploymentType = "FULL_TIME"
	}
	if emp.ConfirmationStatus == "" {
		emp.ConfirmationStatus = "PENDING"
	}
	if emp.AnnualLeaveBalance <= 0 {
		emp.AnnualLeaveBalance = 20
	}
	if err := s.repo.UpsertEmployee(ctx, emp); err != nil {
		return nil, apperror.Internal(fmt.Errorf("hr_service: sync employee: %w", err))
	}
	return emp, nil
}

func (s *HRService) ListEmployees(ctx context.Context, department, status, search string) ([]domain.HREmployee, error) {
	list, err := s.repo.ListEmployees(ctx, department, status, search)
	if err != nil {
		return nil, apperror.Internal(fmt.Errorf("hr_service: list employees: %w", err))
	}
	return list, nil
}

func (s *HRService) GetAnalytics(ctx context.Context) (*domain.HRAnalytics, error) {
	analytics, err := s.repo.GetAnalytics(ctx)
	if err != nil {
		return nil, apperror.Internal(fmt.Errorf("hr_service: analytics: %w", err))
	}
	return analytics, nil
}
