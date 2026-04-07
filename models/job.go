package models

import "time"

const (
	StatusQueued     = "queued"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

type Job struct {
	ID               string    `json:"job_id"`
	SourceType       string    `json:"source_type"`
	OriginalURL      *string   `json:"original_url,omitempty"`
	OriginalText     *string   `json:"-"`
	ContentHash      string    `json:"-"`
	Summary          *string   `json:"summary,omitempty"`
	Status           string    `json:"status"`
	Cached           bool      `json:"cached"`
	ErrorMessage     *string   `json:"error_message,omitempty"`
	ProcessingTimeMS *int      `json:"processing_time_ms,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type SubmitRequest struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

type SubmitResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

type StatusResponse struct {
	JobID     string    `json:"job_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ResultResponse struct {
	JobID            string  `json:"job_id"`
	OriginalURL      *string `json:"original_url,omitempty"`
	Summary          string  `json:"summary"`
	Cached           bool    `json:"cached"`
	ProcessingTimeMS int     `json:"processing_time_ms"`
}
