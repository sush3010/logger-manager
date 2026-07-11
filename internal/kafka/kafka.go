package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/segmentio/kafka-go"

	"logger-manager/internal/config"
)

// Producer publishes messages to Kafka topics.
type Producer struct {
	writer      *kafka.Writer
}

// NewProducer creates a Kafka producer.
func NewProducer(cfg config.KafkaConfig) *Producer {
	w := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.LeastBytes{},
		BatchTimeout: 10 * time.Millisecond,
		RequiredAcks: kafka.RequireOne,
	}
	return &Producer{writer: w}
}

// Publish sends a JSON message to a Kafka topic.
func (p *Producer) Publish(ctx context.Context, topic string, key string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: data,
	}

	return p.writer.WriteMessages(ctx, msg)
}

// Close shuts down the writer.
func (p *Producer) Close() error {
	return p.writer.Close()
}

// Consumer reads messages from a Kafka topic.
type Consumer struct {
	reader *kafka.Reader
}

// NewConsumer creates a Kafka consumer for a specific topic.
func NewConsumer(cfg config.KafkaConfig, topic string) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.Brokers,
		GroupID:  cfg.ConsumerGroup,
		Topic:    topic,
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	return &Consumer{reader: r}
}

// Listen starts consuming messages and dispatches to handler.
func (c *Consumer) Listen(ctx context.Context, handler func(ctx context.Context, msg kafka.Message) error) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				log.Printf("kafka consumer read error: %v", err)
				continue
			}

			if err := handler(ctx, msg); err != nil {
				log.Printf("kafka handler error (topic=%s offset=%d): %v", msg.Topic, msg.Offset, err)
			}
		}
	}
}

// Close shuts down the reader.
func (c *Consumer) Close() error {
	return c.reader.Close()
}
