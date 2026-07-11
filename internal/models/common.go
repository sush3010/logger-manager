package models

// APIResponse is a standard envelope for API responses.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// PaginatedResponse wraps a list with pagination metadata.
type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalCount int64       `json:"total_count"`
	TotalPages int         `json:"total_pages"`
}

// KafkaConfigChangeEvent is published when a service's log config changes.
type KafkaConfigChangeEvent struct {
	EventType   string    `json:"event_type"`
	ServiceName string    `json:"service_name"`
	Config      LogConfig `json:"config"`
}

// KafkaCollectCommand instructs agents on remote services to ship logs.
type KafkaCollectCommand struct {
	JobID    string   `json:"job_id"`
	Services []string `json:"services"`
	FromTime string   `json:"from_time,omitempty"`
	ToTime   string   `json:"to_time,omitempty"`
	ReplyTo  string   `json:"reply_to"`
}
