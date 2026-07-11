package models

import "time"

// ServiceInfo represents a registered microservice for log collection.
type ServiceInfo struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Host       string    `json:"host"`
	Port       int       `json:"port"`
	LogPaths   []string  `json:"log_paths"`
	HealthURL  string    `json:"health_url"`
	IsOnline   bool      `json:"is_online"`
	LastSeenAt time.Time `json:"last_seen_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// RegisterServiceRequest is the payload for registering a microservice.
type RegisterServiceRequest struct {
	Name      string   `json:"name"`
	Host      string   `json:"host"`
	Port      int      `json:"port"`
	LogPaths  []string `json:"log_paths"`
	HealthURL string   `json:"health_url"`
}

// CollectionJob represents a log collection task.
type CollectionJob struct {
	ID             string     `json:"id"`
	Status         string     `json:"status"`
	Services       []string   `json:"services"`
	OutputPath     string     `json:"output_path"`
	IncludeFrom    time.Time  `json:"include_from,omitempty"`
	IncludeTo      time.Time  `json:"include_to,omitempty"`
	CompressOutput bool       `json:"compress_output"`
	CreatedAt      time.Time  `json:"created_at"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	ErrorMessage   string     `json:"error_message,omitempty"`
	TotalSize      int64      `json:"total_size_bytes"`
}

// CreateCollectionJobRequest is the payload for triggering log collection.
type CreateCollectionJobRequest struct {
	Services       []string `json:"services,omitempty"`
	IncludeFrom    string   `json:"include_from,omitempty"`
	IncludeTo      string   `json:"include_to,omitempty"`
	CompressOutput bool     `json:"compress_output"`
}
