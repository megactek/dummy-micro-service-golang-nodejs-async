package logger

import (
	"log/slog"
	"os"
)

// Logger wraps slog.Logger with additional functionality
type Logger struct {
	*slog.Logger
}

// New creates a new logger instance
func New(service string) *Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
		AddSource: false,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler).With("service", service)

	return &Logger{Logger: logger}
}

// NewWithLevel creates a new logger with specified level
func NewWithLevel(service string, level slog.Level) *Logger {
	opts := &slog.HandlerOptions{
		Level: level,
		AddSource: false,
	}

	handler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(handler).With("service", service)

	return &Logger{Logger: logger}
}

// Fatal logs a fatal error and exits the program
func (l *Logger) Fatal(msg string, args ...any) {
	l.Error(msg, args...)
	os.Exit(1)
}
