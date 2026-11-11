package device

import "time"

type Device struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	PhoneNumber     *string    `json:"phone_number"`
	Status          string     `json:"status"`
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

type ListMeta struct {
	NextCursor *string `json:"next_cursor"`
}
