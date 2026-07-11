package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"logger-manager/internal/models"
)

// ServiceRegistryRepository handles service_registry table operations.
type ServiceRegistryRepository struct {
	pool *pgxpool.Pool
}

// NewServiceRegistryRepository creates a new ServiceRegistryRepository.
func NewServiceRegistryRepository(pool *pgxpool.Pool) *ServiceRegistryRepository {
	return &ServiceRegistryRepository{pool: pool}
}

// Register upserts a microservice into the registry.
func (r *ServiceRegistryRepository) Register(ctx context.Context, svc *models.ServiceInfo) error {
	query := `INSERT INTO service_registry
		(id, name, host, port, log_paths, health_url, is_online, last_seen_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		ON CONFLICT (name) DO UPDATE SET
		host = EXCLUDED.host, port = EXCLUDED.port,
		log_paths = EXCLUDED.log_paths, health_url = EXCLUDED.health_url,
		is_online = TRUE, last_seen_at = NOW(), updated_at = NOW()`

	_, err := r.pool.Exec(ctx, query,
		svc.ID, svc.Name, svc.Host, svc.Port, svc.LogPaths,
		svc.HealthURL, true, time.Now().UTC(), svc.CreatedAt, svc.UpdatedAt)
	return err
}

// GetByName returns a service by name.
func (r *ServiceRegistryRepository) GetByName(ctx context.Context, name string) (*models.ServiceInfo, error) {
	var svc models.ServiceInfo
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, host, port, log_paths, health_url, is_online, last_seen_at, created_at, updated_at
		 FROM service_registry WHERE name = $1`, name,
	).Scan(&svc.ID, &svc.Name, &svc.Host, &svc.Port, &svc.LogPaths,
		&svc.HealthURL, &svc.IsOnline, &svc.LastSeenAt, &svc.CreatedAt, &svc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &svc, nil
}

// ListAll returns all registered services.
func (r *ServiceRegistryRepository) ListAll(ctx context.Context) ([]models.ServiceInfo, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, host, port, log_paths, health_url, is_online, last_seen_at, created_at, updated_at
		 FROM service_registry ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.ServiceInfo
	for rows.Next() {
		var svc models.ServiceInfo
		if err := rows.Scan(&svc.ID, &svc.Name, &svc.Host, &svc.Port, &svc.LogPaths,
			&svc.HealthURL, &svc.IsOnline, &svc.LastSeenAt, &svc.CreatedAt, &svc.UpdatedAt); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, nil
}

// ListOnline returns only services marked online.
func (r *ServiceRegistryRepository) ListOnline(ctx context.Context) ([]models.ServiceInfo, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, host, port, log_paths, health_url, is_online, last_seen_at, created_at, updated_at
		 FROM service_registry WHERE is_online = TRUE ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.ServiceInfo
	for rows.Next() {
		var svc models.ServiceInfo
		if err := rows.Scan(&svc.ID, &svc.Name, &svc.Host, &svc.Port, &svc.LogPaths,
			&svc.HealthURL, &svc.IsOnline, &svc.LastSeenAt, &svc.CreatedAt, &svc.UpdatedAt); err != nil {
			return nil, err
		}
		services = append(services, svc)
	}
	return services, nil
}

// Delete removes a service from the registry.
func (r *ServiceRegistryRepository) Delete(ctx context.Context, name string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM service_registry WHERE name = $1`, name)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("service not found: %s", name)
	}
	return nil
}

// MarkOffline sets a service as offline.
func (r *ServiceRegistryRepository) MarkOffline(ctx context.Context, name string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE service_registry SET is_online = FALSE, updated_at = NOW() WHERE name = $1`, name)
	return err
}

// Heartbeat updates last_seen_at and marks service online.
func (r *ServiceRegistryRepository) Heartbeat(ctx context.Context, name string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE service_registry SET is_online = TRUE, last_seen_at = NOW(), updated_at = NOW() WHERE name = $1`,
		name)
	return err
}
