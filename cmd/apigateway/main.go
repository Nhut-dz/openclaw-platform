// Package main is the entry point for the API Gateway service.
//
// The API Gateway is the external-facing service that handles incoming HTTP
// requests, performs routing, rate limiting, authentication, and request
// proxying before forwarding to internal microservices.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/openclaw/openclaw-platform/internal/apigateway"
	"github.com/openclaw/openclaw-platform/pkg/config"
	"github.com/openclaw/openclaw-platform/pkg/logger"
)

func main() {
	cfg := config.Load()
	l := logger.New(cfg.LogLevel).WithService("apigateway")

	l.Info("starting API Gateway", "port", cfg.Port)

	gwCfg := apigateway.GatewayConfig{
		JWTSecret:        cfg.JWTSecret,
		AuthServiceURL:   getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		AgentServiceURL:  getEnv("AGENT_SERVICE_URL", "http://localhost:8082"),
		TaskServiceURL:   getEnv("TASK_SERVICE_URL", "http://localhost:8083"),
		MemoryServiceURL: getEnv("MEMORY_SERVICE_URL", "http://localhost:8084"),
		RateLimitRate:    getEnvFloat("RATE_LIMIT_RATE", 100),
		RateLimitBurst:   getEnvInt("RATE_LIMIT_BURST", 200),
	}

	gw := apigateway.NewGateway(gwCfg)
	gw.SetupRoutes()

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: gw.Handler(),
	}

	// Graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		l.Info("API Gateway listening", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	l.Info("shutting down API Gateway")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
	l.Info("API Gateway stopped")
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}

func getEnvFloat(key string, fallback float64) float64 {
	if v, ok := os.LookupEnv(key); ok {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}
