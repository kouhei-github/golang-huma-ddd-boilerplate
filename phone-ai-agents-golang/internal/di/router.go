package di

import (
	"net/http"
	"strings"
	"your-girlfriend-golang/internal/api/middleware"
	"your-girlfriend-golang/internal/api/public/auth"
	"your-girlfriend-golang/internal/api/user/me"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"your-girlfriend-golang/internal/api/public/hello"
)

func SetupRouter(container *Container) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recovery)
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Compress(1))
	r.Use(middleware.CORS)

	r.Use(createAuthMiddleware(container.AuthMiddleware))

	// Huma API config
	config := huma.DefaultConfig("TODO API", "1.0.0")
	config.DocsPath = "/api/docs"
	config.OpenAPIPath = "/api/openapi"

	// Add security scheme for Bearer token
	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		"bearerAuth": {
			Type:         "http",
			Scheme:       "bearer",
			BearerFormat: "JWT",
			Description:  "JWT Authorization header",
		},
	}

	api := humachi.New(r, config)
	hello.RegisterHealthRoutes(api, container.HelloHandler)
	auth.RegisterAuthRoutes(api, container.AuthenticationHandler)
	me.RegisterMeRoutes(api, container.MeHandler)

	return r
}

// createAuthMiddleware creates a middleware that applies authentication
// only to protected paths (/api/auth/*, /api/tenants/*)
func createAuthMiddleware(authMw *middleware.AuthMiddleware) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := r.URL.Path

			// Apply auth middleware to protected paths
			if !strings.HasPrefix(path, "/api/public/") &&
				!strings.HasPrefix(path, "/api/docs") &&
				!strings.HasPrefix(path, "/api/openapi") {
				authMw.Handler(next).ServeHTTP(w, r)
				return
			}

			// Skip auth for public paths
			next.ServeHTTP(w, r)
		})
	}
}
