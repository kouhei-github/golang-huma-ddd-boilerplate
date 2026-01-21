package middleware

import (
	"net/http"

	"your-girlfriend-golang/internal/utils"
)

// AdminAuthMiddleware handles admin API authentication via headers
type AdminAuthMiddleware struct {
	envConfig utils.EnvConfig
}

// NewAdminAuthMiddleware creates a new admin auth middleware
func NewAdminAuthMiddleware(envConfig utils.EnvConfig) *AdminAuthMiddleware {
	return &AdminAuthMiddleware{
		envConfig: envConfig,
	}
}

// Handler returns the middleware handler
func (m *AdminAuthMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get required headers
		xCompanyID := r.Header.Get("x-company-id")
		xSystemID := r.Header.Get("x-system-id")

		// Get expected values from environment
		expectedCompanyID := m.envConfig.GetAdminXCompanyID()
		expectedSystemID := m.envConfig.GetAdminXSystemID()

		// Validate that environment is configured
		if expectedCompanyID == "" || expectedSystemID == "" {
			http.Error(w, "Admin headers validation not configured", http.StatusInternalServerError)
			return
		}

		// Validate x-company-id header
		if xCompanyID != expectedCompanyID {
			http.Error(w, "Invalid x-company-id header", http.StatusForbidden)
			return
		}

		// Validate x-system-id header
		if xSystemID != expectedSystemID {
			http.Error(w, "Invalid x-system-id header", http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}
