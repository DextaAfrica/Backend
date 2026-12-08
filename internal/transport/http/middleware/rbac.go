package middleware

import (
	"net/http"
	"strings"

	"github.com/DextaAfrica/Backend/internal/apperror"
	"github.com/DextaAfrica/Backend/internal/authtoken"
	"github.com/DextaAfrica/Backend/internal/transport/http/response"
)

// RequireRole ensures the authenticated actor holds one of the required roles.
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := authtoken.ClaimsFromContext(r.Context())
			if claims == nil {
				response.Error(w, r, apperror.Unauthorized("authentication required"))
				return
			}
			if !containsFold(allowedRoles, claims.Role) {
				response.Error(w, r, apperror.Forbidden("insufficient role privileges"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireModule ensures the authenticated admin is authorized for the target operational module.
func RequireModule(moduleName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := authtoken.ClaimsFromContext(r.Context())
			if claims == nil {
				response.Error(w, r, apperror.Unauthorized("authentication required"))
				return
			}
			// Module access comes from explicit grants, including for SUPER_ADMIN.
			if containsFold(claims.AssignedModules, moduleName) {
				next.ServeHTTP(w, r)
				return
			}
			response.Error(w, r, apperror.Forbidden("access to module '"+moduleName+"' is restricted"))
		})
	}
}

// RequireDepartment scopes sensitive modules to the authenticated account's
// authoritative department claim. It intentionally does not grant a blanket
// executive bypass; cross-department access must be explicit in route policy.
func RequireDepartment(allowedDepartments ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims := authtoken.ClaimsFromContext(r.Context())
			if claims == nil {
				response.Error(w, r, apperror.Unauthorized("authentication required"))
				return
			}
			if strings.EqualFold(claims.Role, "PORTAL_SERVICE") {
				for _, dept := range allowedDepartments {
					if containsFold(claims.AssignedModules, dept) {
						next.ServeHTTP(w, r)
						return
					}
				}
			}
			if !containsFold(allowedDepartments, claims.Department) {
				response.Error(w, r, apperror.Forbidden("access to this department is restricted"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func containsFold(values []string, want string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(want)) {
			return true
		}
	}
	return false
}
