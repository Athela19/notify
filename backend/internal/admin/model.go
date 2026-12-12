package admin

import "time"

type TenantSummary struct {
	ID                 string    `json:"id"`
	Name               string    `json:"name"`
	Status             string    `json:"status"`
	Timezone           string    `json:"timezone"`
	DefaultCountryCode string    `json:"default_country_code"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	DeviceCount        int64     `json:"device_count"`
	UserCount          int64     `json:"user_count"`
}

type TenantDetail struct {
	TenantSummary
	OutboundToday           int64 `json:"outbound_today"`
	InboundToday            int64 `json:"inbound_today"`
	OutboundSuccessfulMonth int64 `json:"outbound_successful_this_month"`
	OutboundCostMonthIDR    int64 `json:"outbound_cost_this_month_idr"`
}

type DeviceSummary struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	TenantName      string     `json:"tenant_name"`
	Name            string     `json:"name"`
	PhoneNumber     string     `json:"phone_number,omitempty"`
	Status          string     `json:"status"`
	LastConnectedAt *time.Time `json:"last_connected_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type WebhookFailure struct {
	ID            string     `json:"id"`
	TenantID      string     `json:"tenant_id"`
	TenantName    string     `json:"tenant_name,omitempty"`
	EndpointID    string     `json:"endpoint_id"`
	EventType     string     `json:"event_type,omitempty"`
	Status        string     `json:"status"`
	Attempt       int64      `json:"attempt"`
	HTTPStatus    *int       `json:"http_status,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	NextAttemptAt *time.Time `json:"next_attempt_at,omitempty"`
}

type AuditEntry struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id,omitempty"`
	ActorType    string    `json:"actor_type"`
	ActorID      string    `json:"actor_id,omitempty"`
	Action       string    `json:"action"`
	ResourceType string    `json:"resource_type"`
	ResourceID   string    `json:"resource_id,omitempty"`
	IP           string    `json:"ip,omitempty"`
	RequestID    string    `json:"request_id,omitempty"`
	Reason       string    `json:"reason,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type TenantFilter struct {
	Query   string
	Status  string
	Page    int
	PerPage int
}

type DeviceFilter struct {
	Query    string
	Status   string
	TenantID string
	Page     int
	PerPage  int
}

type WebhookFilter struct {
	Query    string
	Status   string
	TenantID string
	Page     int
	PerPage  int
}

type AuditFilter struct {
	TenantID     string
	Action       string
	ResourceType string
	ActorType    string
	ActorID      string
	From         *time.Time
	To           *time.Time
	Page         int
	PerPage      int
}
