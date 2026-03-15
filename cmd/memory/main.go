// Package main is the entry point for the Memory service.
//
// The Memory service provides persistent key-value memory storage for agents
// with namespacing, TTL-based expiration, and prefix search.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/openclaw/openclaw-platform/internal/memory"
	"github.com/openclaw/openclaw-platform/pkg/config"
	"github.com/openclaw/openclaw-platform/pkg/logger"
)

func main() {
	cfg := config.Load()
	l := logger.New(cfg.LogLevel)

	l.Info("starting Memory Service", "port", cfg.Port)

	// Build service stack: store -> service -> handler.
	store := memory.NewMemoryMapStore()
	svc := memory.NewMemoryService(store)
	handler := memory.NewHandler(svc)

	mux := http.NewServeMux()

	// Health check.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok","service":"memory"}`)
	})

	// Register memory routes.
	handler.RegisterRoutes(mux)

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
	l.Info("shutting down Memory Service")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}
