package middleware

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"
	"your-girlfriend-golang/internal/domain/interface/external"

	db "your-girlfriend-golang/internal/db/sqlc"
	"your-girlfriend-golang/internal/utils"
)

// ContextKey type for context values
type ContextKey string

const (
	// UserContextKey is the key for the authenticated user in context
	UserContextKey ContextKey = "user"
	// TenantContextKey is the key for the tenant info in context
	TenantContextKey ContextKey = "tenant"
)

// AuthenticatedUser represents the authenticated user from context
type AuthenticatedUser struct {
	UserId string `json:"user_id"`
}

// JWKS represents JSON Web Key Set
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// JWK represents a JSON Web Key
type JWK struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// AuthMiddleware handles JWT validation
type AuthMiddleware struct {
	envConfig   utils.EnvConfig
	queries     db.Querier
	jwksCache   *JWKS
	jwksCacheMu sync.RWMutex
	cacheTime   time.Time
	httpClient  *http.Client
	jwtToken    external.JwtToken
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(envConfig utils.EnvConfig, queries db.Querier, token external.JwtToken) *AuthMiddleware {
	return &AuthMiddleware{
		envConfig:  envConfig,
		queries:    queries,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		jwtToken:   token,
	}
}

// Handler returns the middleware handler
func (m *AuthMiddleware) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Authorization header required", http.StatusUnauthorized)
			return
		}

		// Check Bearer token format
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		jwtClaims, err := m.jwtToken.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// Create authenticated user
		authUser := AuthenticatedUser{
			UserId: jwtClaims.UserID,
		}

		// Add user to context
		ctx := context.WithValue(r.Context(), UserContextKey, authUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetAuthenticatedUser retrieves the authenticated user from context
func GetAuthenticatedUser(ctx context.Context) *AuthenticatedUser {
	user, ok := ctx.Value(UserContextKey).(AuthenticatedUser)
	if !ok {
		return nil
	}
	return &user
}
