package broadcast

import (
	"encoding/json"
	"time"
)

type Broadcast struct {
	ID                string          `json:"id"`
	TenantID          string          `json:"tenant_id"`
	DeviceID          string          `json:"device_id"`
	Name              string          `json:"name"`
	Type              string          `json:"type"`
	Content           json.RawMessage `json:"content"`
	Status            string          `json:"status"`
	AllowedActions    []string        `json:"allowed_actions"`
	Total             int             `json:"total"`
	Queued            int             `json:"queued"`
	Sent              int             `json:"sent"`
	Failed            int             `json:"failed"`
	Skipped           int             `json:"skipped"`
	CreatedAt         time.Time       `json:"created_at"`
	StartedAt         *time.Time      `json:"started_at,omitempty"`
	FinishedAt        *time.Time      `json:"finished_at,omitempty"`
	ScheduledAt       *time.Time      `json:"scheduled_at,omitempty"`
	DeviceName        *string         `json:"device_name,omitempty"`
	EstimatedFinishAt *time.Time      `json:"estimated_finish_at,omitempty"`
}

type Recipient struct {
	ID            string    `json:"id"`
	BroadcastID   string    `json:"broadcast_id"`
	TenantID      string    `json:"tenant_id,omitempty"`
	PhoneNumber   string    `json:"phone_number"`
	MessageID     *string   `json:"message_id,omitempty"`
	Status        string    `json:"status"`
	FailureCode   *string   `json:"failure_code,omitempty"`
	FailureReason *string   `json:"failure_reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type CreateInput struct {
	DeviceID    string
	Name        string
	Text        string
	Recipients  []string
	MediaPath   string
	MediaMIME   string
	MediaName   string
	RequestID   string
	ScheduledAt *time.Time
}

type UpdateInput struct {
	Name        *string
	Text        *string
	ScheduledAt *time.Time
}

type ListFilter struct {
	DeviceID string
	Status   string
	Q        string
	Page     int
	PerPage  int
}

type RecipientFilter struct {
	Status string
	Q      string
	Limit  int
	Offset int
}

type ListMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}
