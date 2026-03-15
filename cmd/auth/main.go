// Package main is the entry point for the Authentication service.
//
// The Authentication service manages JWT token issuance and validation,
// user registration and login, and role-based access control (RBAC).
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/openclaw/openclaw-platform/internal/auth"
	"github.com/openclaw/openclaw-platform/pkg/config"
	"github.com/openclaw/openclaw-platform/pkg/logger"
)

func main() {
	cfg := config.Load()
	cfg.ServiceName = "auth"

	l := logger.New(cfg.LogLevel).WithService(cfg.ServiceName)

	// Use a default JWT secret in development if none is configured.
	jwtSecret := cfg.JWTSecret
	if jwtSecret == "" {
		jwtSecret = "openclaw-dev-secret-change-in-production"
		l.Warn("using default JWT secret; set JWT_SECRET for production")
	}

	store := auth.NewMemoryStore()
	service := auth.NewAuthService(store, jwtSecret)
	handler := auth.NewHandler(service)

	mux := http.NewServeMux()

	// Public routes.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok","service":"auth"}`)
	})
	mux.HandleFunc("/auth/register", handler.HandleRegister)
	mux.HandleFunc("/auth/login", handler.HandleLogin)
	mux.HandleFunc("/auth/validate", handler.HandleValidate)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		l.Info("auth service listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	l.Info("shutting down auth service")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}
