package device

import "time"

type Device struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	PhoneNumber     *string    `json:"phone_number"`
	Status          string     `json:"status"`
	AllowedActions  []string   `json:"allowed_actions"`
	SendPausedUntil *time.Time `json:"send_paused_until"`
	LastConnectedAt *time.Time `json:"last_connected_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CreateInput struct {
	Name string
}

type Meta struct {
	IP        string
	RequestID string
}

type ListFilter struct {
	Query   string
	Status  string
	Page    int
	PerPage int
}

type ListMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

type ListResult struct {
	Devices []Device
	Meta    ListMeta
}
