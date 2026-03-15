package apigateway

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/openclaw/openclaw-platform/internal/auth"
)

// GatewayConfig holds configuration for the API Gateway.
type GatewayConfig struct {
	// JWTSecret is the shared secret used to validate JWT tokens.
	JWTSecret string

	// Service URLs for backend proxying.
	AuthServiceURL  string
	AgentServiceURL string
	TaskServiceURL  string
	MemoryServiceURL string

	// RateLimit settings.
	RateLimitRate  float64 // tokens per second
	RateLimitBurst int     // max burst size
}

// Gateway is the main API Gateway that combines routing, proxying,
// authentication, and rate limiting.
type Gateway struct {
	config      GatewayConfig
	router      *Router
	proxy       *ReverseProxy
	rateLimiter *RateLimiter
	jwtSecret   string
}

// NewGateway creates a fully configured Gateway from the given config.
func NewGateway(cfg GatewayConfig) *Gateway {
	registry := ServiceRegistry{
		"auth":  cfg.AuthServiceURL,
		"agent": cfg.AgentServiceURL,
		"task":  cfg.TaskServiceURL,
		"memory": cfg.MemoryServiceURL,
	}

	rate := cfg.RateLimitRate
	if rate <= 0 {
		rate = 100 // default: 100 requests per second
	}
	burst := cfg.RateLimitBurst
	if burst <= 0 {
		burst = 200
	}

	return &Gateway{
		config:      cfg,
		router:      NewRouter(),
		proxy:       NewReverseProxy(registry),
		rateLimiter: NewRateLimiter(rate, burst),
		jwtSecret:   cfg.JWTSecret,
	}
}

// SetupRoutes configures all gateway routes. Public routes (health, auth)
// do not require authentication; API routes require a valid JWT.
func (gw *Gateway) SetupRoutes() {
	// Health check — no auth required.
	gw.router.Handle("GET", "/health", gw.healthHandler)

	// Auth routes — no auth required (login, register, validate).
	gw.router.HandlePrefix("", "/auth/", gw.proxy.ProxyHandler("auth", "/auth"))
	gw.router.Handle("", "/auth", gw.proxy.ProxyHandler("auth", "/auth"))

	// Protected API routes — require valid JWT.
	authMiddleware := Middleware(func(next http.Handler) http.Handler {
		return gw.authMiddleware(next)
	})

	apiGroup := gw.router.Group("", authMiddleware)
	apiGroup.HandlePrefix("", "/api/agents/", gw.proxy.ProxyHandler("agent", "/api/agents"))
	apiGroup.HandlePrefix("", "/api/agents", gw.proxy.ProxyHandler("agent", "/api/agents"))
	apiGroup.HandlePrefix("", "/api/tasks/", gw.proxy.ProxyHandler("task", "/api/tasks"))
	apiGroup.HandlePrefix("", "/api/tasks", gw.proxy.ProxyHandler("task", "/api/tasks"))
	apiGroup.HandlePrefix("", "/api/memory/", gw.proxy.ProxyHandler("memory", "/api/memory"))
	apiGroup.HandlePrefix("", "/api/memory", gw.proxy.ProxyHandler("memory", "/api/memory"))
}

// Handler returns the Gateway's http.Handler with the full middleware chain
// applied: Recovery → Logging → CORS → RateLimit → routing.
func (gw *Gateway) Handler() http.Handler {
	chain := ChainMiddleware(
		RecoveryMiddleware,
		LoggingMiddleware,
		CORSMiddleware,
		gw.rateLimiter.RateLimitMiddleware,
	)
	return chain(gw.router)
}

// healthHandler responds with a simple JSON health status.
func (gw *Gateway) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"service": "apigateway",
	})
}

// authMiddleware validates the JWT token from the Authorization header and
// injects claims into the request context.
func (gw *Gateway) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeGatewayError(w, http.StatusUnauthorized, "missing authorization header")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			writeGatewayError(w, http.StatusUnauthorized, "invalid authorization header format")
			return
		}

		claims, err := auth.ValidateToken(token, gw.jwtSecret)
		if err != nil {
			switch err {
			case auth.ErrExpiredToken:
				writeGatewayError(w, http.StatusUnauthorized, "token has expired")
			default:
				writeGatewayError(w, http.StatusUnauthorized, "invalid token")
			}
			return
		}

		ctx := auth.ContextWithClaims(r.Context(), claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// writeGatewayError writes a JSON error response.
func writeGatewayError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
