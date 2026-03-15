// Package main is the entry point for the API Gateway service.
//
// The API Gateway is the external-facing service that handles incoming HTTP
// and gRPC requests, performs routing, rate limiting, and request validation
// before forwarding to internal microservices.
//
// TODO: Add dependencies:
//   - grpc-gateway for HTTP/gRPC transcoding
//   - chi or gin for HTTP routing
//   - opentelemetry for distributed tracing
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/openclaw/openclaw-platform/pkg/config"
	"github.com/openclaw/openclaw-platform/pkg/logger"
)

func main() {
	cfg := config.Load()
	l := logger.New(cfg.LogLevel)

	l.Info("starting API Gateway", "port", cfg.Port)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok","service":"apigateway"}`)
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: mux,
	}

	// Graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	l.Info("shutting down API Gateway")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}
