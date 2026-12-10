package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/DextaAfrica/Backend/internal/authtoken"
	"github.com/DextaAfrica/Backend/internal/domain"
	"github.com/DextaAfrica/Backend/internal/service"
	"github.com/DextaAfrica/Backend/internal/transport/http/handlers"
	"github.com/DextaAfrica/Backend/internal/transport/http/middleware"
)

type mockCertRepo struct{}

func (m *mockCertRepo) UpsertTemplate(ctx context.Context, tpl *domain.CertificateTemplate) error {
	return nil
}
func (m *mockCertRepo) ListTemplates(ctx context.Context) ([]domain.CertificateTemplate, error) {
	return nil, nil
}
func (m *mockCertRepo) DeleteTemplate(ctx context.Context, id string) error { return nil }
func (m *mockCertRepo) UpsertBatchWithRecipients(ctx context.Context, batch *domain.CertificateBatch) error {
	return nil
}
func (m *mockCertRepo) ListBatches(ctx context.Context) ([]domain.CertificateBatch, error) {
	return nil, nil
}
func (m *mockCertRepo) VerifyByCode(ctx context.Context, code string) (*domain.CertificateVerification, error) {
	now := time.Now().UTC()
	return &domain.CertificateVerification{
		CertificateCode: code,
		FullName:        "Ada Lovelace",
		ProgramName:     "Dexta Academy",
		BatchTitle:      "Cohort 1",
		TemplateName:    "Executive Certificate",
		Status:          "SENT",
		IssuedAt:        &now,
	}, nil
}

func TestCertificateVerify_RequiresServiceAuthAndStripsPII(t *testing.T) {
	const secret = "dexta-test-secret-at-least-32-chars-long"
	certSvc := service.NewCertificateService(&mockCertRepo{})
	h := handlers.NewCertificateHandler(certSvc)

	r := chi.NewRouter()
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAdmin(secret))
		r.Use(middleware.RequireRole(string(domain.RoleSuperAdmin), "PORTAL_SERVICE"))
		r.Get("/certificates/verify/{code}", h.Verify)
	})

	// 1. Unauthenticated request must be rejected with 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/certificates/verify/DXC-123", nil)
	recUnauth := httptest.NewRecorder()
	r.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated verify, got %d", recUnauth.Code)
	}

	// 2. Non-service standard ADMIN role must be rejected with 403
	adminToken, err := authtoken.Generate([]byte(secret), "a1", "admin@dextaafrica.com", time.Minute)
	if err != nil {
		t.Fatalf("generate admin token: %v", err)
	}
	reqForbidden := httptest.NewRequest(http.MethodGet, "/certificates/verify/DXC-123", nil)
	reqForbidden.Header.Set("Authorization", "Bearer "+adminToken)
	recForbidden := httptest.NewRecorder()
	r.ServeHTTP(recForbidden, reqForbidden)
	if recForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for standard ADMIN role, got %d", recForbidden.Code)
	}

	// 3. Signed PORTAL_SERVICE token succeeds and contains zero PII (no email/id/batchId)
	svcToken, err := authtoken.GenerateWithDetails([]byte(secret), "portal", "portal@dextaafrica.com", "PORTAL_SERVICE", []string{"operations"}, "", time.Minute)
	if err != nil {
		t.Fatalf("generate service token: %v", err)
	}
	reqOK := httptest.NewRequest(http.MethodGet, "/certificates/verify/DXC-123", nil)
	reqOK.Header.Set("Authorization", "Bearer "+svcToken)
	recOK := httptest.NewRecorder()
	r.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for PORTAL_SERVICE token, got %d (%s)", recOK.Code, recOK.Body.String())
	}

	bodyStr := recOK.Body.String()
	for _, forbiddenField := range []string{`"email"`, `"id"`, `"batchId"`} {
		if strings.Contains(bodyStr, forbiddenField) {
			t.Fatalf("expected PII/internal field %s to be stripped from verification response, got: %s", forbiddenField, bodyStr)
		}
	}

	var parsed struct {
		Data domain.CertificateVerification `json:"data"`
	}
	if err := json.Unmarshal(recOK.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("decode verification response: %v", err)
	}
	if parsed.Data.CertificateCode != "DXC-123" || parsed.Data.FullName != "Ada Lovelace" {
		t.Fatalf("unexpected verification payload: %+v", parsed.Data)
	}
}
