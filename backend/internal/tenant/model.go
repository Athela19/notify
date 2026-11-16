package tenant

import "time"

type Tenant struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Status             string    `json:"status"`
	Timezone           string    `json:"timezone"`
	DefaultCountryCode string    `json:"default_country_code"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type UpdateInput struct {
	Name               *string `json:"name"`
	Timezone           *string `json:"timezone"`
	DefaultCountryCode *string `json:"default_country_code"`
}

type Meta struct {
	IP        string
	RequestID string
}
