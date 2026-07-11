package fluentd

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"logger-manager/internal/config"
	"logger-manager/internal/models"
)

// Forwarder sends log entries to a Fluentd instance via TCP or UDP.
type Forwarder struct {
	cfg       config.FluentdConfig
	conn      net.Conn
	mu        sync.Mutex
	buffer    chan *fluentdMessage
	done      chan struct{}
	connected bool
}

type fluentdMessage struct {
	Tag    string      `json:"tag"`
	Time   int64       `json:"time"`
	Record interface{} `json:"record"`
}

// NewForwarder creates a Fluentd forwarder.
func NewForwarder(cfg config.FluentdConfig) *Forwarder {
	f := &Forwarder{
		cfg:    cfg,
		buffer: make(chan *fluentdMessage, cfg.BufferSize),
		done:   make(chan struct{}),
	}
	return f
}

// Start connects to Fluentd and begins the flush loop.
func (f *Forwarder) Start(ctx context.Context) error {
	if !f.cfg.Enabled {
		log.Println("fluentd forwarder disabled")
		return nil
	}

	if err := f.connect(); err != nil {
		log.Printf("fluentd initial connection failed (will retry): %v", err)
	}

	go f.flushLoop(ctx)
	return nil
}

// Forward queues a log entry for sending to Fluentd.
func (f *Forwarder) Forward(entry models.LogEntry) {
	if !f.cfg.Enabled {
		return
	}

	record := map[string]interface{}{
		"service":     entry.ServiceName,
		"level":       string(entry.Level),
		"message":     entry.Message,
		"timestamp":   entry.Timestamp.Format(time.RFC3339Nano),
		"caller":      entry.Caller,
		"stack_trace": entry.StackTrace,
		"trace_id":    entry.TraceID,
		"span_id":     entry.SpanID,
		"hostname":    entry.Hostname,
	}
	for k, v := range entry.Fields {
		record[k] = v
	}

	tag := f.cfg.Tag + "." + entry.ServiceName

	msg := &fluentdMessage{
		Tag:    tag,
		Time:   entry.Timestamp.Unix(),
		Record: record,
	}

	select {
	case f.buffer <- msg:
	default:
		log.Printf("fluentd buffer full, dropping log entry from %s", entry.ServiceName)
	}
}

// ForwardBatch sends multiple entries at once.
func (f *Forwarder) ForwardBatch(entries []models.LogEntry) {
	for i := range entries {
		f.Forward(entries[i])
	}
}

// Close drains the buffer and disconnects.
func (f *Forwarder) Close() error {
	close(f.done)

	// Drain remaining messages.
	for {
		select {
		case msg := <-f.buffer:
			_ = f.sendMessage(msg)
		default:
			f.mu.Lock()
			defer f.mu.Unlock()
			if f.conn != nil {
				return f.conn.Close()
			}
			return nil
		}
	}
}

func (f *Forwarder) connect() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	addr := fmt.Sprintf("%s:%d", f.cfg.Host, f.cfg.Port)
	conn, err := net.DialTimeout(f.cfg.Protocol, addr, 5*time.Second)
	if err != nil {
		f.connected = false
		return fmt.Errorf("connect to fluentd at %s: %w", addr, err)
	}

	f.conn = conn
	f.connected = true
	log.Printf("connected to fluentd at %s", addr)
	return nil
}

func (f *Forwarder) reconnect() {
	for i := 0; i < f.cfg.RetryCount; i++ {
		if err := f.connect(); err == nil {
			return
		}
		time.Sleep(f.cfg.RetryDelay)
	}
	log.Printf("fluentd reconnection failed after %d attempts", f.cfg.RetryCount)
}

func (f *Forwarder) flushLoop(ctx context.Context) {
	ticker := time.NewTicker(f.cfg.FlushInterval)
	defer ticker.Stop()

	var batch []*fluentdMessage

	for {
		select {
		case <-ctx.Done():
			return
		case <-f.done:
			return
		case msg := <-f.buffer:
			batch = append(batch, msg)
			if len(batch) >= f.cfg.BufferSize/2 {
				f.flushBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				f.flushBatch(batch)
				batch = batch[:0]
			}
		}
	}
}

func (f *Forwarder) flushBatch(batch []*fluentdMessage) {
	for _, msg := range batch {
		if err := f.sendMessage(msg); err != nil {
			log.Printf("fluentd send error: %v, reconnecting...", err)
			f.reconnect()
			// Retry once after reconnect.
			_ = f.sendMessage(msg)
		}
	}
}

func (f *Forwarder) sendMessage(msg *fluentdMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.conn == nil || !f.connected {
		return fmt.Errorf("not connected to fluentd")
	}

	// Fluentd forward protocol: [tag, time, record] as JSON line.
	payload := []interface{}{msg.Tag, msg.Time, msg.Record}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	data = append(data, '\n')

	_ = f.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err = f.conn.Write(data)
	return err
}
