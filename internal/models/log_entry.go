package models

import "time"

// LogEntry represents a single log record received from a microservice.
type LogEntry struct {
	ID          string            `json:"id"`
	ServiceName string            `json:"service_name"`
	Level       LogLevel          `json:"level"`
	Message     string            `json:"message"`
	Timestamp   time.Time         `json:"timestamp"`
	Caller      string            `json:"caller,omitempty"`
	StackTrace  string            `json:"stack_trace,omitempty"`
	TraceID     string            `json:"trace_id,omitempty"`
	SpanID      string            `json:"span_id,omitempty"`
	Fields      map[string]string `json:"fields,omitempty"`
	Hostname    string            `json:"hostname,omitempty"`
}

// LogQuery specifies filters for log retrieval.
type LogQuery struct {
	ServiceName string    `json:"service_name,omitempty"`
	Level       LogLevel  `json:"level,omitempty"`
	StartTime   time.Time `json:"start_time,omitempty"`
	EndTime     time.Time `json:"end_time,omitempty"`
	Search      string    `json:"search,omitempty"`
	TraceID     string    `json:"trace_id,omitempty"`
	Page        int       `json:"page"`
	PageSize    int       `json:"page_size"`
}

// LogBatch is a batch of log entries sent via Kafka.
type LogBatch struct {
	ServiceName string     `json:"service_name"`
	Entries     []LogEntry `json:"entries"`
}
