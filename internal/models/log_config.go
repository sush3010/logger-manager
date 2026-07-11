package models

import "time"

// LogLevel represents supported log levels.
type LogLevel string

const (
	LogLevelTrace LogLevel = "trace"
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
	LogLevelFatal LogLevel = "fatal"
)

// LogBackend represents the logging library to use.
type LogBackend string

const (
	BackendZerolog LogBackend = "zerolog"
	BackendLogrus  LogBackend = "logrus"
)

// LogFormat represents the output format.
type LogFormat string

const (
	FormatJSON    LogFormat = "json"
	FormatText    LogFormat = "text"
	FormatConsole LogFormat = "console"
)

// LogConfig defines per-service logging configuration stored in DB.
type LogConfig struct {
	ID              string     `json:"id"`
	ServiceName     string     `json:"service_name"`
	Backend         LogBackend `json:"backend"`
	Level           LogLevel   `json:"level"`
	Format          LogFormat  `json:"format"`
	OutputPaths     []string   `json:"output_paths"`
	EnableCaller    bool       `json:"enable_caller"`
	EnableStack     bool       `json:"enable_stack_trace"`
	MaxFileSizeMB   int        `json:"max_file_size_mb"`
	MaxBackups      int        `json:"max_backups"`
	MaxAgeDays      int        `json:"max_age_days"`
	CompressRotated bool       `json:"compress_rotated"`
	CustomFields    map[string]string `json:"custom_fields,omitempty"`
	FluentdEnabled  bool       `json:"fluentd_enabled"`
	KafkaEnabled    bool       `json:"kafka_enabled"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// CreateLogConfigRequest is the payload for creating a log config.
type CreateLogConfigRequest struct {
	ServiceName     string            `json:"service_name"`
	Backend         LogBackend        `json:"backend"`
	Level           LogLevel          `json:"level"`
	Format          LogFormat         `json:"format"`
	OutputPaths     []string          `json:"output_paths,omitempty"`
	EnableCaller    bool              `json:"enable_caller"`
	EnableStack     bool              `json:"enable_stack_trace"`
	MaxFileSizeMB   int               `json:"max_file_size_mb"`
	MaxBackups      int               `json:"max_backups"`
	MaxAgeDays      int               `json:"max_age_days"`
	CompressRotated bool              `json:"compress_rotated"`
	CustomFields    map[string]string `json:"custom_fields,omitempty"`
	FluentdEnabled  bool              `json:"fluentd_enabled"`
	KafkaEnabled    bool              `json:"kafka_enabled"`
}

// UpdateLogConfigRequest is the payload for updating a log config.
type UpdateLogConfigRequest struct {
	Backend         *LogBackend        `json:"backend,omitempty"`
	Level           *LogLevel          `json:"level,omitempty"`
	Format          *LogFormat         `json:"format,omitempty"`
	OutputPaths     []string           `json:"output_paths,omitempty"`
	EnableCaller    *bool              `json:"enable_caller,omitempty"`
	EnableStack     *bool              `json:"enable_stack_trace,omitempty"`
	MaxFileSizeMB   *int               `json:"max_file_size_mb,omitempty"`
	MaxBackups      *int               `json:"max_backups,omitempty"`
	MaxAgeDays      *int               `json:"max_age_days,omitempty"`
	CompressRotated *bool              `json:"compress_rotated,omitempty"`
	CustomFields    map[string]string  `json:"custom_fields,omitempty"`
	FluentdEnabled  *bool              `json:"fluentd_enabled,omitempty"`
	KafkaEnabled    *bool              `json:"kafka_enabled,omitempty"`
	IsActive        *bool              `json:"is_active,omitempty"`
}
