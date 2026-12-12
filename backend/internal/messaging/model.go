package messaging

import (
	"encoding/json"
	"time"
)

type Contact struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	DeviceID    string    `json:"device_id"`
	JID         string    `json:"jid"`
	LID         *string   `json:"lid,omitempty"`
	PhoneNumber *string   `json:"phone_number,omitempty"`
	DisplayName *string   `json:"display_name,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Conversation struct {
	ID            string     `json:"id"`
	TenantID      string     `json:"tenant_id"`
	DeviceID      string     `json:"device_id"`
	ContactID     string     `json:"contact_id"`
	LastMessageID *string    `json:"last_message_id,omitempty"`
	LastMessageAt *time.Time `json:"last_message_at,omitempty"`
	UnreadCount   int        `json:"unread_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	ContactPhone *string `json:"contact_phone,omitempty"`
	ContactName  *string `json:"contact_name,omitempty"`
	ContactJID   *string `json:"contact_jid,omitempty"`
	Preview      *string `json:"preview,omitempty"`
	DeviceName   *string `json:"device_name,omitempty"`
	DeviceStatus *string `json:"device_status,omitempty"`
	AvatarURL    *string `json:"avatar_url,omitempty"`
}

type Message struct {
	ID                string          `json:"id"`
	TenantID          string          `json:"tenant_id"`
	DeviceID          string          `json:"device_id"`
	ConversationID    string          `json:"conversation_id"`
	Direction         string          `json:"direction"`
	Type              string          `json:"type"`
	Content           json.RawMessage `json:"content"`
	Status            string          `json:"status"`
	AllowedActions    []string        `json:"allowed_actions"`
	ProviderMessageID *string         `json:"provider_message_id,omitempty"`
	ClientReference   *string         `json:"client_reference,omitempty"`
	Source            string          `json:"source"`
	FailureCode       *string         `json:"failure_code,omitempty"`
	FailureReason     *string         `json:"failure_reason,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
	SentAt            *time.Time      `json:"sent_at,omitempty"`
	DeliveredAt       *time.Time      `json:"delivered_at,omitempty"`
	ReadAt            *time.Time      `json:"read_at,omitempty"`
	To                *string         `json:"to,omitempty"`
	DeviceName        *string         `json:"device_name,omitempty"`
	DevicePhone       *string         `json:"device_phone,omitempty"`
}

type StatusEvent struct {
	ID         string          `json:"id"`
	MessageID  string          `json:"message_id"`
	Status     string          `json:"status"`
	OccurredAt time.Time       `json:"occurred_at"`
	RawRef     json.RawMessage `json:"raw_ref,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

type MediaFile struct {
	Path string
	MIME string
	Name string
}

type SendInput struct {
	DeviceID        string
	To              string
	Text            string
	ClientReference string
	IdempotencyKey  string
	MsgType         string
	MediaPath       string
	MediaMIME       string
	MediaName       string
	RequestID       string
	Spread          bool
	RunAtBase       time.Time
}

type ReplyInput struct {
	Text      string
	MsgType   string
	MediaPath string
	MediaMIME string
	MediaName string
	RequestID string
}

type ListFilter struct {
	DeviceID  string
	ContactID string
	Direction string
	Status    string
	From      *time.Time
	To        *time.Time
	Cursor    string
	Limit     int
	Page      int
	PerPage   int
	Search    string
}

type CursorMeta struct {
	NextCursor *string `json:"next_cursor"`
	Limit      int     `json:"limit"`
}

type PageMeta struct {
	Page       int `json:"page"`
	PerPage    int `json:"per_page"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}
