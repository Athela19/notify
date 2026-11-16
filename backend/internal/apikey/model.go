package apikey

import "time"

type Key struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	KeyHash    string     `json:"-"`
	Scopes     []string   `json:"scopes"`
	Status     string     `json:"status"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type TenantInfo struct {
	ID       string
	Name     string
	Status   string
	Timezone string
}

type FoundKey struct {
	Key    Key
	Tenant TenantInfo
}

type CreateInput struct {
	Name      string     `json:"name"`
	ExpiresAt *time.Time `json:"expires_at"`
}

type CreateResult struct {
	Key    Key    `json:"api_key"`
	Secret string `json:"key"`
}

type ListFilter struct {
	Q       string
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

type Meta struct {
	IP        string
	RequestID string
}
