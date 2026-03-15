// Package main is the entry point for the Agent Manager service.
//
// The Agent Manager handles agent lifecycle management including registration,
// state tracking, capability discovery, and health monitoring of all agents
// in the platform.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/openclaw/openclaw-platform/internal/agentmanager"
	"github.com/openclaw/openclaw-platform/pkg/config"
	"github.com/openclaw/openclaw-platform/pkg/logger"
)

func main() {
	cfg := config.Load()
	l := logger.New(cfg.LogLevel)

	l.Info("starting Agent Manager", "port", cfg.Port)

	// Initialise in-memory store, service, and HTTP handler.
	store := agentmanager.NewMemoryAgentStore()
	svc := agentmanager.NewAgentManagerService(store)
	handler := agentmanager.NewHandler(svc)

	mux := http.NewServeMux()

	// Health check endpoint.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok","service":"agentmanager"}`)
	})

	// Register agent manager REST routes.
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

	l.Info("Agent Manager is ready", "port", cfg.Port)

	<-ctx.Done()
	l.Info("shutting down Agent Manager")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}
