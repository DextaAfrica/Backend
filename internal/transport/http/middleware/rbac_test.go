package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DextaAfrica/Backend/internal/authtoken"
)

func TestRequireRoleAndModule(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	roleMiddleware := RequireRole("SUPER_ADMIN")
	moduleMiddleware := RequireModule("approvals")

	// 1. Unauthorized actor (no claims)
	req := httptest.NewRequest("GET", "/admin/test", nil)
	rr := httptest.NewRecorder()
	roleMiddleware(handler).ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized, got %d", rr.Code)
	}

	// 2. Insufficient Role
	regularClaims := &authtoken.Claims{
		AdminID:         "admin-1",
		Role:            "EDITOR",
		AssignedModules: []string{"operations"},
	}
	ctxWithRegular := authtoken.ContextWithClaims(req.Context(), regularClaims)
	rr = httptest.NewRecorder()
	roleMiddleware(handler).ServeHTTP(rr, req.WithContext(ctxWithRegular))
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for EDITOR on SUPER_ADMIN gate, got %d", rr.Code)
	}

	// 3. Module Denial
	rr = httptest.NewRecorder()
	moduleMiddleware(handler).ServeHTTP(rr, req.WithContext(ctxWithRegular))
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for missing 'approvals' module, got %d", rr.Code)
	}

	// 4. Authorized Super Admin
	superClaims := &authtoken.Claims{
		AdminID:         "super-1",
		Role:            "SUPER_ADMIN",
		AssignedModules: []string{"operations", "approvals"},
	}
	ctxWithSuper := authtoken.ContextWithClaims(req.Context(), superClaims)

	rr = httptest.NewRecorder()
	roleMiddleware(handler).ServeHTTP(rr, req.WithContext(ctxWithSuper))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for SUPER_ADMIN, got %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	moduleMiddleware(handler).ServeHTTP(rr, req.WithContext(ctxWithSuper))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for SUPER_ADMIN on module gate, got %d", rr.Code)
	}
}

func TestRequireDepartmentIsolation(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	hrGate := RequireDepartment("HR", "HUMAN RESOURCES", "EXECUTIVE")
	itGate := RequireDepartment("IT", "EXECUTIVE")

	// Non-HR user must be blocked from HR even if they have other claims
	req := httptest.NewRequest("GET", "/admin/hr/employees", nil)
	opsCtx := authtoken.ContextWithClaims(req.Context(), &authtoken.Claims{
		AdminID:    "ops-1",
		Role:       "ADMIN",
		Department: "OPERATIONS",
	})
	rr := httptest.NewRecorder()
	hrGate(handler).ServeHTTP(rr, req.WithContext(opsCtx))
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for OPERATIONS on HR gate, got %d", rr.Code)
	}

	// PORTAL_SERVICE with "hr" module can access HR, but NOT IT
	serviceHrCtx := authtoken.ContextWithClaims(req.Context(), &authtoken.Claims{
		AdminID:         "svc-1",
		Role:            "PORTAL_SERVICE",
		AssignedModules: []string{"hr"},
	})
	rr = httptest.NewRecorder()
	hrGate(handler).ServeHTTP(rr, req.WithContext(serviceHrCtx))
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for PORTAL_SERVICE(hr) on HR gate, got %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	itGate(handler).ServeHTTP(rr, req.WithContext(serviceHrCtx))
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for PORTAL_SERVICE(hr) on IT gate, got %d", rr.Code)
	}
}
