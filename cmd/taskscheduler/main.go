// Package main is the entry point for the Task Scheduler service.
//
// The Task Scheduler distributes tasks across available agents based on
// capabilities, load, priority, and dependencies. It manages task queues,
// retries, and completion tracking.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/openclaw/openclaw-platform/internal/taskscheduler"
	"github.com/openclaw/openclaw-platform/pkg/config"
	"github.com/openclaw/openclaw-platform/pkg/logger"
)

func main() {
	cfg := config.Load()
	l := logger.New(cfg.LogLevel)

	l.Info("starting Task Scheduler", "port", cfg.Port)

	store := taskscheduler.NewMemoryTaskStore()
	svc := taskscheduler.NewTaskSchedulerService(store)
	handler := taskscheduler.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ok","service":"taskscheduler"}`)
	})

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
	l.Info("shutting down Task Scheduler")
	if err := server.Shutdown(context.Background()); err != nil {
		log.Fatalf("server shutdown error: %v", err)
	}
}
