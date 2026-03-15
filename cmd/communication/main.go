// Package main is the entry point for the Communication service.
//
// The Communication service handles inter-agent messaging, event streaming,
// pub/sub channels, and broadcast notifications. It enables agents to
// collaborate by exchanging structured messages.
//
// TODO: Add dependencies:
//   - gRPC server with streaming
//   - Redis Pub/Sub or NATS for message brokering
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

	l.Info("starting Communication Service", "port", cfg.Port)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok","service":"communication"}`)
	})

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: mux,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-ctx.Done()
	l.Info("shutting down Communication Service")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}
