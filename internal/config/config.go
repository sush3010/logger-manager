package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the logger-manager service.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Kafka    KafkaConfig
	Fluentd  FluentdConfig
	Collector CollectorConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
	MaxConns int
}

// KafkaConfig holds Kafka broker configuration.
type KafkaConfig struct {
	Brokers        []string
	ConsumerGroup  string
	LogTopic       string
	ConfigTopic    string
	CollectTopic   string
	CollectReply   string
}

// FluentdConfig holds Fluentd forwarding settings.
type FluentdConfig struct {
	Enabled      bool
	Host         string
	Port         int
	Tag          string
	Protocol     string
	RetryCount   int
	RetryDelay   time.Duration
	BufferSize   int
	FlushInterval time.Duration
}

// CollectorConfig holds log collection settings.
type CollectorConfig struct {
	OutputDir       string
	TempDir         string
	MaxConcurrent   int
	TimeoutPerSvc   time.Duration
	RetentionDays   int
}

// Load reads configuration from environment variables with defaults.
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         envOrDefault("SERVER_PORT", "8090"),
			ReadTimeout:  envDurationOrDefault("SERVER_READ_TIMEOUT", 15*time.Second),
			WriteTimeout: envDurationOrDefault("SERVER_WRITE_TIMEOUT", 15*time.Second),
		},
		Database: DatabaseConfig{
			Host:     envOrDefault("DB_HOST", "localhost"),
			Port:     envOrDefault("DB_PORT", "5432"),
			User:     envOrDefault("DB_USER", "loggermgr"),
			Password: envOrDefault("DB_PASSWORD", ""),
			DBName:   envOrDefault("DB_NAME", "loggermanager"),
			SSLMode:  envOrDefault("DB_SSL_MODE", "disable"),
			MaxConns: envIntOrDefault("DB_MAX_CONNS", 10),
		},
		Kafka: KafkaConfig{
			Brokers:       envSliceOrDefault("KAFKA_BROKERS", []string{"localhost:9092"}),
			ConsumerGroup: envOrDefault("KAFKA_CONSUMER_GROUP", "logger-mgr-group"),
			LogTopic:      envOrDefault("KAFKA_LOG_TOPIC", "logmgr.logs"),
			ConfigTopic:   envOrDefault("KAFKA_CONFIG_TOPIC", "logmgr.config-changes"),
			CollectTopic:  envOrDefault("KAFKA_COLLECT_TOPIC", "logmgr.collect-cmd"),
			CollectReply:  envOrDefault("KAFKA_COLLECT_REPLY", "logmgr.collect-reply"),
		},
		Fluentd: FluentdConfig{
			Enabled:       envBoolOrDefault("FLUENTD_ENABLED", true),
			Host:          envOrDefault("FLUENTD_HOST", "localhost"),
			Port:          envIntOrDefault("FLUENTD_PORT", 24224),
			Tag:           envOrDefault("FLUENTD_TAG", "logmgr"),
			Protocol:      envOrDefault("FLUENTD_PROTOCOL", "tcp"),
			RetryCount:    envIntOrDefault("FLUENTD_RETRY_COUNT", 3),
			RetryDelay:    envDurationOrDefault("FLUENTD_RETRY_DELAY", 2*time.Second),
			BufferSize:    envIntOrDefault("FLUENTD_BUFFER_SIZE", 1000),
			FlushInterval: envDurationOrDefault("FLUENTD_FLUSH_INTERVAL", 5*time.Second),
		},
		Collector: CollectorConfig{
			OutputDir:     envOrDefault("COLLECTOR_OUTPUT_DIR", "/var/log/logger-manager/collected"),
			TempDir:       envOrDefault("COLLECTOR_TEMP_DIR", "/tmp/logger-manager"),
			MaxConcurrent: envIntOrDefault("COLLECTOR_MAX_CONCURRENT", 5),
			TimeoutPerSvc: envDurationOrDefault("COLLECTOR_TIMEOUT_PER_SVC", 60*time.Second),
			RetentionDays: envIntOrDefault("COLLECTOR_RETENTION_DAYS", 30),
		},
	}
}

// DSN returns the PostgreSQL connection string.
func (d *DatabaseConfig) DSN() string {
	return "postgres://" + d.User + ":" + d.Password +
		"@" + d.Host + ":" + d.Port +
		"/" + d.DBName + "?sslmode=" + d.SSLMode
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envBoolOrDefault(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}

func envDurationOrDefault(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func envSliceOrDefault(key string, fallback []string) []string {
	if v := os.Getenv(key); v != "" {
		var result []string
		start := 0
		for i := 0; i < len(v); i++ {
			if v[i] == ',' {
				token := v[start:i]
				if token != "" {
					result = append(result, token)
				}
				start = i + 1
			}
		}
		if token := v[start:]; token != "" {
			result = append(result, token)
		}
		if len(result) > 0 {
			return result
		}
	}
	return fallback
}
