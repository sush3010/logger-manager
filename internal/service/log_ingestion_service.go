package service

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	kafkago "github.com/segmentio/kafka-go"

	"logger-manager/internal/config"
	"logger-manager/internal/fluentd"
	"logger-manager/internal/kafka"
	"logger-manager/internal/models"
	"logger-manager/internal/repository"
)

// LogIngestionService handles receiving, storing, and forwarding log entries.
type LogIngestionService struct {
	entryRepo *repository.LogEntryRepository
	forwarder *fluentd.Forwarder
	producer  *kafka.Producer
	consumer  *kafka.Consumer
	kafkaCfg  config.KafkaConfig
}

// NewLogIngestionService creates a new LogIngestionService.
func NewLogIngestionService(
	entryRepo *repository.LogEntryRepository,
	forwarder *fluentd.Forwarder,
	producer *kafka.Producer,
	kafkaCfg config.KafkaConfig,
) *LogIngestionService {
	return &LogIngestionService{
		entryRepo: entryRepo,
		forwarder: forwarder,
		producer:  producer,
		kafkaCfg:  kafkaCfg,
	}
}

// IngestEntry processes a single log entry: store in DB + forward to Fluentd.
func (s *LogIngestionService) IngestEntry(ctx context.Context, entry models.LogEntry) error {
	if entry.ID == "" {
		entry.ID = uuid.New().String()
	}
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}

	// Store in PostgreSQL.
	if err := s.entryRepo.Insert(ctx, &entry); err != nil {
		log.Printf("failed to store log entry: %v", err)
	}

	// Forward to Fluentd.
	if s.forwarder != nil {
		s.forwarder.Forward(entry)
	}

	return nil
}

// IngestBatch processes a batch of log entries.
func (s *LogIngestionService) IngestBatch(ctx context.Context, batch models.LogBatch) error {
	for i := range batch.Entries {
		if batch.Entries[i].ID == "" {
			batch.Entries[i].ID = uuid.New().String()
		}
		if batch.Entries[i].ServiceName == "" {
			batch.Entries[i].ServiceName = batch.ServiceName
		}
		if batch.Entries[i].Timestamp.IsZero() {
			batch.Entries[i].Timestamp = time.Now().UTC()
		}
	}

	// Batch insert into DB.
	if err := s.entryRepo.InsertBatch(ctx, batch.Entries); err != nil {
		log.Printf("failed to store log batch: %v", err)
	}

	// Forward to Fluentd.
	if s.forwarder != nil {
		s.forwarder.ForwardBatch(batch.Entries)
	}

	return nil
}

// QueryLogs retrieves logs based on filters.
func (s *LogIngestionService) QueryLogs(ctx context.Context, q models.LogQuery) ([]models.LogEntry, int64, error) {
	return s.entryRepo.Query(ctx, q)
}

// PurgeLogs removes old log entries.
func (s *LogIngestionService) PurgeLogs(ctx context.Context, days int) (int64, error) {
	return s.entryRepo.PurgeOlderThan(ctx, days)
}

// StartKafkaConsumer begins consuming log entries from the Kafka log topic.
func (s *LogIngestionService) StartKafkaConsumer(ctx context.Context, kafkaCfg config.KafkaConfig) {
	consumer := kafka.NewConsumer(kafkaCfg, kafkaCfg.LogTopic)
	s.consumer = consumer

	go consumer.Listen(ctx, func(ctx context.Context, msg kafkago.Message) error {
		// Try batch first.
		var batch models.LogBatch
		if err := json.Unmarshal(msg.Value, &batch); err == nil && len(batch.Entries) > 0 {
			return s.IngestBatch(ctx, batch)
		}

		// Try single entry.
		var entry models.LogEntry
		if err := json.Unmarshal(msg.Value, &entry); err != nil {
			log.Printf("failed to unmarshal kafka log message: %v", err)
			return nil
		}

		return s.IngestEntry(ctx, entry)
	})

	log.Printf("kafka log consumer started on topic %s", kafkaCfg.LogTopic)
}

// StopKafkaConsumer shuts down the consumer.
func (s *LogIngestionService) StopKafkaConsumer() {
	if s.consumer != nil {
		_ = s.consumer.Close()
	}
}
