package webhook

import (
	"encoding/json"
	"errors"
	"time"
)

var (
	ErrNotFound         = errors.New("webhook not found")
	ErrUnauthorized     = errors.New("unauthorized")
	ErrEmailNotVerified = errors.New("email not verified")
)

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string { return "validation failed" }

func invalid(field, message string) error {
	return ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}

type Endpoint struct {
	ID                  string     `json:"id"`
	TenantID            string     `json:"tenant_id"`
	URL                 string     `json:"url"`
	Events              []string   `json:"events"`
	Status              string     `json:"status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	SecretRotatedAt     *time.Time `json:"secret_rotated_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
	LastDeliveryAt      *time.Time `json:"last_delivery_at,omitempty"`
	SuccessRate         float64    `json:"success_rate"`
	HasSecret           bool       `json:"has_secret"`
}

type EndpointInput struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Status string   `json:"status"`
}

type CreateResult struct {
	Endpoint Endpoint `json:"endpoint"`
	Secret   string   `json:"secret"`
}

type RotateResult struct {
	Secret string `json:"secret"`
}

type TestResult struct {
	EventID    string `json:"event_id"`
	DeliveryID string `json:"delivery_id"`
}

type Event struct {
	ID         string          `json:"id"`
	TenantID   string          `json:"tenant_id"`
	Type       string          `json:"type"`
	Payload    json.RawMessage `json:"payload"`
	OccurredAt time.Time       `json:"occurred_at"`
}

type Delivery struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	EndpointID      string     `json:"endpoint_id"`
	EventID         string     `json:"event_id"`
	EventType       string     `json:"event_type"`
	Attempt         int        `json:"attempt"`
	HTTPStatus      *int       `json:"http_status,omitempty"`
	ResponseMS      *int       `json:"response_ms,omitempty"`
	ResponseSnippet string     `json:"response_snippet"`
	Status          string     `json:"status"`
	NextAttemptAt   *time.Time `json:"next_attempt_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type ListFilter struct {
	Q       string
	Status  string
	Page    int
	PerPage int
}

type DeliveryFilter struct {
	Status    string
	EventType string
	Page      int
	PerPage   int
}

type ListMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type Meta struct {
	IP        string
	RequestID string
}

type eventPayload struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	Data       any       `json:"data"`
}
