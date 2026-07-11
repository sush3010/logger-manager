package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"logger-manager/internal/config"
	"logger-manager/internal/kafka"
	"logger-manager/internal/models"
	"logger-manager/internal/repository"
)

// LogConfigService manages log configuration business logic.
type LogConfigService struct {
	configRepo *repository.LogConfigRepository
	producer   *kafka.Producer
	kafkaCfg   config.KafkaConfig
}

// NewLogConfigService creates a new LogConfigService.
func NewLogConfigService(
	configRepo *repository.LogConfigRepository,
	producer *kafka.Producer,
	kafkaCfg config.KafkaConfig,
) *LogConfigService {
	return &LogConfigService{
		configRepo: configRepo,
		producer:   producer,
		kafkaCfg:   kafkaCfg,
	}
}

// Create creates a new log config and broadcasts the change via Kafka.
func (s *LogConfigService) Create(ctx context.Context, req models.CreateLogConfigRequest) (*models.LogConfig, error) {
	if req.ServiceName == "" {
		return nil, fmt.Errorf("service_name is required")
	}
	if req.Backend == "" {
		req.Backend = models.BackendZerolog
	}
	if req.Level == "" {
		req.Level = models.LogLevelInfo
	}
	if req.Format == "" {
		req.Format = models.FormatJSON
	}

	now := time.Now().UTC()
	cfg := &models.LogConfig{
		ID:              uuid.New().String(),
		ServiceName:     req.ServiceName,
		Backend:         req.Backend,
		Level:           req.Level,
		Format:          req.Format,
		OutputPaths:     req.OutputPaths,
		EnableCaller:    req.EnableCaller,
		EnableStack:     req.EnableStack,
		MaxFileSizeMB:   req.MaxFileSizeMB,
		MaxBackups:      req.MaxBackups,
		MaxAgeDays:      req.MaxAgeDays,
		CompressRotated: req.CompressRotated,
		CustomFields:    req.CustomFields,
		FluentdEnabled:  req.FluentdEnabled,
		KafkaEnabled:    req.KafkaEnabled,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if cfg.MaxFileSizeMB == 0 {
		cfg.MaxFileSizeMB = 100
	}
	if cfg.MaxBackups == 0 {
		cfg.MaxBackups = 5
	}
	if cfg.MaxAgeDays == 0 {
		cfg.MaxAgeDays = 30
	}

	if err := s.configRepo.Create(ctx, cfg); err != nil {
		return nil, fmt.Errorf("create log config: %w", err)
	}

	s.broadcastConfigChange(ctx, "config.created", cfg)
	return cfg, nil
}

// Get retrieves a log config by ID.
func (s *LogConfigService) Get(ctx context.Context, id string) (*models.LogConfig, error) {
	return s.configRepo.GetByID(ctx, id)
}

// GetByServiceName retrieves a log config by service name.
func (s *LogConfigService) GetByServiceName(ctx context.Context, name string) (*models.LogConfig, error) {
	return s.configRepo.GetByServiceName(ctx, name)
}

// List returns a paginated list of log configs.
func (s *LogConfigService) List(ctx context.Context, page, pageSize int) ([]models.LogConfig, int64, error) {
	return s.configRepo.List(ctx, page, pageSize)
}

// Update modifies a log config and broadcasts the change.
func (s *LogConfigService) Update(ctx context.Context, id string, req models.UpdateLogConfigRequest) (*models.LogConfig, error) {
	cfg, err := s.configRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Backend != nil {
		cfg.Backend = *req.Backend
	}
	if req.Level != nil {
		cfg.Level = *req.Level
	}
	if req.Format != nil {
		cfg.Format = *req.Format
	}
	if req.OutputPaths != nil {
		cfg.OutputPaths = req.OutputPaths
	}
	if req.EnableCaller != nil {
		cfg.EnableCaller = *req.EnableCaller
	}
	if req.EnableStack != nil {
		cfg.EnableStack = *req.EnableStack
	}
	if req.MaxFileSizeMB != nil {
		cfg.MaxFileSizeMB = *req.MaxFileSizeMB
	}
	if req.MaxBackups != nil {
		cfg.MaxBackups = *req.MaxBackups
	}
	if req.MaxAgeDays != nil {
		cfg.MaxAgeDays = *req.MaxAgeDays
	}
	if req.CompressRotated != nil {
		cfg.CompressRotated = *req.CompressRotated
	}
	if req.CustomFields != nil {
		cfg.CustomFields = req.CustomFields
	}
	if req.FluentdEnabled != nil {
		cfg.FluentdEnabled = *req.FluentdEnabled
	}
	if req.KafkaEnabled != nil {
		cfg.KafkaEnabled = *req.KafkaEnabled
	}
	if req.IsActive != nil {
		cfg.IsActive = *req.IsActive
	}

	if err := s.configRepo.Update(ctx, cfg); err != nil {
		return nil, err
	}

	s.broadcastConfigChange(ctx, "config.updated", cfg)
	return cfg, nil
}

// Delete removes a log config.
func (s *LogConfigService) Delete(ctx context.Context, id string) error {
	cfg, err := s.configRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if err := s.configRepo.Delete(ctx, id); err != nil {
		return err
	}

	s.broadcastConfigChange(ctx, "config.deleted", cfg)
	return nil
}

func (s *LogConfigService) broadcastConfigChange(ctx context.Context, eventType string, cfg *models.LogConfig) {
	if s.producer == nil {
		return
	}

	event := models.KafkaConfigChangeEvent{
		EventType:   eventType,
		ServiceName: cfg.ServiceName,
		Config:      *cfg,
	}

	if err := s.producer.Publish(ctx, s.kafkaCfg.ConfigTopic, cfg.ServiceName, event); err != nil {
		log.Printf("failed to publish config change event: %v", err)
	}
}
