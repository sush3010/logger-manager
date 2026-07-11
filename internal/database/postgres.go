package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"logger-manager/internal/config"
)

// PostgresDB wraps a pgx connection pool.
type PostgresDB struct {
	Pool *pgxpool.Pool
}

// NewPostgresDB creates a connection pool and runs migrations.
func NewPostgresDB(ctx context.Context, cfg config.DatabaseConfig) (*PostgresDB, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}
	poolCfg.MaxConns = int32(cfg.MaxConns)

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("connect to db: %w", err)
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	db := &PostgresDB{Pool: pool}
	if err = db.runMigrations(ctx); err != nil {
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return db, nil
}

// Close shuts down the connection pool.
func (db *PostgresDB) Close() {
	db.Pool.Close()
}

func (db *PostgresDB) runMigrations(ctx context.Context) error {
	ddl := `
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";

	CREATE TABLE IF NOT EXISTS log_configs (
		id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		service_name    VARCHAR(256) NOT NULL UNIQUE,
		backend         VARCHAR(32)  NOT NULL DEFAULT 'zerolog',
		level           VARCHAR(32)  NOT NULL DEFAULT 'info',
		format          VARCHAR(32)  NOT NULL DEFAULT 'json',
		output_paths    TEXT[]       NOT NULL DEFAULT '{}',
		enable_caller   BOOLEAN      NOT NULL DEFAULT FALSE,
		enable_stack    BOOLEAN      NOT NULL DEFAULT FALSE,
		max_file_size_mb INT         NOT NULL DEFAULT 100,
		max_backups     INT          NOT NULL DEFAULT 5,
		max_age_days    INT          NOT NULL DEFAULT 30,
		compress_rotated BOOLEAN     NOT NULL DEFAULT TRUE,
		custom_fields   JSONB        NOT NULL DEFAULT '{}',
		fluentd_enabled BOOLEAN      NOT NULL DEFAULT TRUE,
		kafka_enabled   BOOLEAN      NOT NULL DEFAULT TRUE,
		is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
		created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
		updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS service_registry (
		id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name         VARCHAR(256) NOT NULL UNIQUE,
		host         VARCHAR(256) NOT NULL,
		port         INT          NOT NULL,
		log_paths    TEXT[]       NOT NULL DEFAULT '{}',
		health_url   VARCHAR(512) NOT NULL DEFAULT '',
		is_online    BOOLEAN      NOT NULL DEFAULT FALSE,
		last_seen_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
		created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
		updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
	);

	CREATE TABLE IF NOT EXISTS collection_jobs (
		id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		status          VARCHAR(32)  NOT NULL DEFAULT 'pending',
		services        TEXT[]       NOT NULL DEFAULT '{}',
		output_path     TEXT         NOT NULL DEFAULT '',
		include_from    TIMESTAMPTZ,
		include_to      TIMESTAMPTZ,
		compress_output BOOLEAN      NOT NULL DEFAULT TRUE,
		created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
		completed_at    TIMESTAMPTZ,
		error_message   TEXT         NOT NULL DEFAULT '',
		total_size      BIGINT       NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS log_entries (
		id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		service_name VARCHAR(256)  NOT NULL,
		level        VARCHAR(32)   NOT NULL,
		message      TEXT          NOT NULL,
		timestamp    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
		caller       TEXT          NOT NULL DEFAULT '',
		stack_trace  TEXT          NOT NULL DEFAULT '',
		trace_id     VARCHAR(64)   NOT NULL DEFAULT '',
		span_id      VARCHAR(32)   NOT NULL DEFAULT '',
		fields       JSONB         NOT NULL DEFAULT '{}',
		hostname     VARCHAR(256)  NOT NULL DEFAULT ''
	);

	CREATE INDEX IF NOT EXISTS idx_log_entries_service ON log_entries(service_name);
	CREATE INDEX IF NOT EXISTS idx_log_entries_level ON log_entries(level);
	CREATE INDEX IF NOT EXISTS idx_log_entries_timestamp ON log_entries(timestamp DESC);
	CREATE INDEX IF NOT EXISTS idx_log_entries_trace ON log_entries(trace_id) WHERE trace_id != '';
	`

	_, err := db.Pool.Exec(ctx, ddl)
	return err
}
