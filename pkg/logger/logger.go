// Package logger provides structured logging for all services.
//
// Uses the standard library log/slog package introduced in Go 1.21.
// TODO: Add log rotation, external sink support (Loki, ELK), and
// correlation ID propagation for distributed tracing.
package logger

import (
	"log/slog"
	"os"
)

// Logger wraps slog.Logger with convenience methods.
type Logger struct {
	*slog.Logger
}

// New creates a new structured logger at the specified level.
// Supported levels: "debug", "info", "warn", "error".
func New(level string) *Logger {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     logLevel,
		AddSource: logLevel == slog.LevelDebug,
	})

	return &Logger{
		Logger: slog.New(handler),
	}
}

// WithService returns a logger with the service name attached.
func (l *Logger) WithService(name string) *Logger {
	return &Logger{
		Logger: l.Logger.With("service", name),
	}
}
