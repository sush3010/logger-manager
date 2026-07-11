package engine

import (
	"io"

	"logger-manager/internal/models"
)

// Logger is the abstraction layer that both zerolog and logrus engines implement.
type Logger interface {
	Trace(msg string, fields map[string]string)
	Debug(msg string, fields map[string]string)
	Info(msg string, fields map[string]string)
	Warn(msg string, fields map[string]string)
	Error(msg string, fields map[string]string)
	Fatal(msg string, fields map[string]string)
	SetLevel(level models.LogLevel)
	GetWriter() io.Writer
}

// NewLogger creates a Logger based on the given LogConfig.
func NewLogger(cfg models.LogConfig, extraWriters ...io.Writer) Logger {
	switch cfg.Backend {
	case models.BackendLogrus:
		return newLogrusLogger(cfg, extraWriters...)
	default:
		return newZerologLogger(cfg, extraWriters...)
	}
}
