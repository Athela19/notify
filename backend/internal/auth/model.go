package auth

import "time"

type User struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	PendingEmail    string     `json:"pending_email,omitempty"`
	Role            string     `json:"role"`
	Status          string     `json:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type Tenant struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Timezone string `json:"timezone"`
}

type Tokens struct {
	Access  string
	Refresh string
	CSRF    string
}

type Result struct {
	User   User
	Tenant Tenant
	Tokens Tokens
}

type Session struct {
	ID       string
	UserID   string
	FamilyID string
}

type SessionInfo struct {
	ID         string     `json:"id"`
	IP         string     `json:"ip"`
	UserAgent  string     `json:"user_agent"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	Current    bool       `json:"current"`
}

type Meta struct {
	IP        string
	UserAgent string
	RequestID string
}

type Purpose string

const (
	PurposeVerifyEmail   Purpose = "verify_email"
	PurposeChangeEmail   Purpose = "change_email"
	PurposeResetPassword Purpose = "reset_password"
)
