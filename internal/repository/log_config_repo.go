package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"logger-manager/internal/models"
)

// LogConfigRepository handles log_configs table operations.
type LogConfigRepository struct {
	pool *pgxpool.Pool
}

// NewLogConfigRepository creates a new LogConfigRepository.
func NewLogConfigRepository(pool *pgxpool.Pool) *LogConfigRepository {
	return &LogConfigRepository{pool: pool}
}

// Create inserts a new log config.
func (r *LogConfigRepository) Create(ctx context.Context, cfg *models.LogConfig) error {
	customFieldsJSON, _ := json.Marshal(cfg.CustomFields)
	query := `INSERT INTO log_configs
		(id, service_name, backend, level, format, output_paths, enable_caller,
		 enable_stack, max_file_size_mb, max_backups, max_age_days, compress_rotated,
		 custom_fields, fluentd_enabled, kafka_enabled, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`

	_, err := r.pool.Exec(ctx, query,
		cfg.ID, cfg.ServiceName, cfg.Backend, cfg.Level, cfg.Format, cfg.OutputPaths,
		cfg.EnableCaller, cfg.EnableStack, cfg.MaxFileSizeMB, cfg.MaxBackups,
		cfg.MaxAgeDays, cfg.CompressRotated, customFieldsJSON,
		cfg.FluentdEnabled, cfg.KafkaEnabled, cfg.IsActive,
		cfg.CreatedAt, cfg.UpdatedAt)
	return err
}

// GetByID returns a log config by ID.
func (r *LogConfigRepository) GetByID(ctx context.Context, id string) (*models.LogConfig, error) {
	query := `SELECT id, service_name, backend, level, format, output_paths, enable_caller,
		enable_stack, max_file_size_mb, max_backups, max_age_days, compress_rotated,
		custom_fields, fluentd_enabled, kafka_enabled, is_active, created_at, updated_at
		FROM log_configs WHERE id = $1`
	return r.scanConfig(r.pool.QueryRow(ctx, query, id))
}

// GetByServiceName returns a log config by service name.
func (r *LogConfigRepository) GetByServiceName(ctx context.Context, name string) (*models.LogConfig, error) {
	query := `SELECT id, service_name, backend, level, format, output_paths, enable_caller,
		enable_stack, max_file_size_mb, max_backups, max_age_days, compress_rotated,
		custom_fields, fluentd_enabled, kafka_enabled, is_active, created_at, updated_at
		FROM log_configs WHERE service_name = $1`
	return r.scanConfig(r.pool.QueryRow(ctx, query, name))
}

// List returns a paginated list of log configs.
func (r *LogConfigRepository) List(ctx context.Context, page, pageSize int) ([]models.LogConfig, int64, error) {
	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM log_configs`).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	rows, err := r.pool.Query(ctx,
		`SELECT id, service_name, backend, level, format, output_paths, enable_caller,
		 enable_stack, max_file_size_mb, max_backups, max_age_days, compress_rotated,
		 custom_fields, fluentd_enabled, kafka_enabled, is_active, created_at, updated_at
		 FROM log_configs ORDER BY service_name LIMIT $1 OFFSET $2`, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var configs []models.LogConfig
	for rows.Next() {
		cfg, err := r.scanConfigFromRows(rows)
		if err != nil {
			return nil, 0, err
		}
		configs = append(configs, *cfg)
	}
	return configs, total, nil
}

// Update modifies a log config.
func (r *LogConfigRepository) Update(ctx context.Context, cfg *models.LogConfig) error {
	customFieldsJSON, _ := json.Marshal(cfg.CustomFields)
	query := `UPDATE log_configs SET
		backend=$1, level=$2, format=$3, output_paths=$4, enable_caller=$5,
		enable_stack=$6, max_file_size_mb=$7, max_backups=$8, max_age_days=$9,
		compress_rotated=$10, custom_fields=$11, fluentd_enabled=$12,
		kafka_enabled=$13, is_active=$14, updated_at=NOW()
		WHERE id=$15`

	tag, err := r.pool.Exec(ctx, query,
		cfg.Backend, cfg.Level, cfg.Format, cfg.OutputPaths,
		cfg.EnableCaller, cfg.EnableStack, cfg.MaxFileSizeMB, cfg.MaxBackups,
		cfg.MaxAgeDays, cfg.CompressRotated, customFieldsJSON,
		cfg.FluentdEnabled, cfg.KafkaEnabled, cfg.IsActive, cfg.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("log config not found: %s", cfg.ID)
	}
	return nil
}

// Delete removes a log config by ID.
func (r *LogConfigRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM log_configs WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("log config not found: %s", id)
	}
	return nil
}

func (r *LogConfigRepository) scanConfig(row pgx.Row) (*models.LogConfig, error) {
	var cfg models.LogConfig
	var customFieldsJSON []byte
	err := row.Scan(
		&cfg.ID, &cfg.ServiceName, &cfg.Backend, &cfg.Level, &cfg.Format, &cfg.OutputPaths,
		&cfg.EnableCaller, &cfg.EnableStack, &cfg.MaxFileSizeMB, &cfg.MaxBackups,
		&cfg.MaxAgeDays, &cfg.CompressRotated, &customFieldsJSON,
		&cfg.FluentdEnabled, &cfg.KafkaEnabled, &cfg.IsActive,
		&cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if customFieldsJSON != nil {
		_ = json.Unmarshal(customFieldsJSON, &cfg.CustomFields)
	}
	return &cfg, nil
}

func (r *LogConfigRepository) scanConfigFromRows(rows pgx.Rows) (*models.LogConfig, error) {
	var cfg models.LogConfig
	var customFieldsJSON []byte
	err := rows.Scan(
		&cfg.ID, &cfg.ServiceName, &cfg.Backend, &cfg.Level, &cfg.Format, &cfg.OutputPaths,
		&cfg.EnableCaller, &cfg.EnableStack, &cfg.MaxFileSizeMB, &cfg.MaxBackups,
		&cfg.MaxAgeDays, &cfg.CompressRotated, &customFieldsJSON,
		&cfg.FluentdEnabled, &cfg.KafkaEnabled, &cfg.IsActive,
		&cfg.CreatedAt, &cfg.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if customFieldsJSON != nil {
		_ = json.Unmarshal(customFieldsJSON, &cfg.CustomFields)
	}
	return &cfg, nil
}
