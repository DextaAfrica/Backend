package handlers

import (
	"net/http"
	"time"

	"github.com/DextaAfrica/Backend/internal/domain"
	"github.com/DextaAfrica/Backend/internal/service"
	"github.com/DextaAfrica/Backend/internal/transport/http/request"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

type HRHandler struct {
	hr *service.HRService
}

func NewHRHandler(hr *service.HRService) *HRHandler {
	return &HRHandler{hr: hr}
}

type syncEmployeeRequest struct {
	EmployeeNumber string  `json:"employeeNumber"`
	FullName       string  `json:"fullName"`
	WorkEmail      string  `json:"workEmail"`
	Phone          string  `json:"phone"`
	Department     string  `json:"department"`
	JobTitle       string  `json:"jobTitle"`
	EmploymentType string  `json:"employmentType"`
	Status         string  `json:"status"`
	StartDate      string  `json:"startDate"`
	BaseSalary     float64 `json:"baseSalary"`
	Allowances     float64 `json:"allowances"`
}

// Admin: POST /admin/hr/employees/sync
func (h *HRHandler) SyncEmployee(w http.ResponseWriter, r *http.Request) {
	var req syncEmployeeRequest
	if err := request.Decode(w, r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	start := time.Now()
	if req.StartDate != "" {
		if t, err := time.Parse(time.RFC3339, req.StartDate); err == nil {
			start = t
		} else if t2, err2 := time.Parse("2006-01-02", req.StartDate); err2 == nil {
			start = t2
		}
	}

	emp := &domain.HREmployee{
		EmployeeNumber: req.EmployeeNumber,
		FullName:       req.FullName,
		WorkEmail:      req.WorkEmail,
		Phone:          req.Phone,
		Department:     req.Department,
		JobTitle:       req.JobTitle,
		EmploymentType: req.EmploymentType,
		Status:         req.Status,
		StartDate:      start,
		BaseSalary:     req.BaseSalary,
		Allowances:     req.Allowances,
	}

	saved, err := h.hr.SyncEmployee(r.Context(), emp)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, saved)
}

// Admin: GET /admin/hr/employees
func (h *HRHandler) ListEmployees(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, err := h.hr.ListEmployees(r.Context(), q.Get("department"), q.Get("status"), q.Get("search"))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, list)
}

// Admin: GET /admin/hr/analytics
func (h *HRHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.hr.GetAnalytics(r.Context())
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, analytics)
}
