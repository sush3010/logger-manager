package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"logger-manager/internal/models"
	"logger-manager/internal/repository"
)

// ServiceRegistryService manages the microservice registry.
type ServiceRegistryService struct {
	registryRepo *repository.ServiceRegistryRepository
}

// NewServiceRegistryService creates a new ServiceRegistryService.
func NewServiceRegistryService(registryRepo *repository.ServiceRegistryRepository) *ServiceRegistryService {
	return &ServiceRegistryService{registryRepo: registryRepo}
}

// Register adds or updates a microservice in the registry.
func (s *ServiceRegistryService) Register(ctx context.Context, req models.RegisterServiceRequest) (*models.ServiceInfo, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("service name is required")
	}
	if req.Host == "" {
		return nil, fmt.Errorf("host is required")
	}

	now := time.Now().UTC()
	svc := &models.ServiceInfo{
		ID:         uuid.New().String(),
		Name:       req.Name,
		Host:       req.Host,
		Port:       req.Port,
		LogPaths:   req.LogPaths,
		HealthURL:  req.HealthURL,
		IsOnline:   true,
		LastSeenAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.registryRepo.Register(ctx, svc); err != nil {
		return nil, fmt.Errorf("register service: %w", err)
	}

	return svc, nil
}

// List returns all registered services.
func (s *ServiceRegistryService) List(ctx context.Context) ([]models.ServiceInfo, error) {
	return s.registryRepo.ListAll(ctx)
}

// ListOnline returns only online services.
func (s *ServiceRegistryService) ListOnline(ctx context.Context) ([]models.ServiceInfo, error) {
	return s.registryRepo.ListOnline(ctx)
}

// Heartbeat marks a service as alive.
func (s *ServiceRegistryService) Heartbeat(ctx context.Context, name string) error {
	return s.registryRepo.Heartbeat(ctx, name)
}

// Deregister removes a service from the registry.
func (s *ServiceRegistryService) Deregister(ctx context.Context, name string) error {
	return s.registryRepo.Delete(ctx, name)
}

// MarkStaleOffline marks services that haven't sent a heartbeat recently as offline.
func (s *ServiceRegistryService) MarkStaleOffline(ctx context.Context, staleThreshold time.Duration) {
	services, err := s.registryRepo.ListAll(ctx)
	if err != nil {
		log.Printf("failed to list services for stale check: %v", err)
		return
	}

	for _, svc := range services {
		if svc.IsOnline && time.Since(svc.LastSeenAt) > staleThreshold {
			if err := s.registryRepo.MarkOffline(ctx, svc.Name); err != nil {
				log.Printf("failed to mark %s offline: %v", svc.Name, err)
			} else {
				log.Printf("marked service %s as offline (last seen: %s)", svc.Name, svc.LastSeenAt)
			}
		}
	}
}
