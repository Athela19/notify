package dashboard

import "time"

const OutboundDailyLimit = 500

type Overview struct {
	TotalDevices        int64 `json:"total_devices"`
	ConnectedDevices    int64 `json:"connected_devices"`
	DisconnectedDevices int64 `json:"disconnected_devices"`
	TotalMessages       int64 `json:"total_messages"`
	SentMessages        int64 `json:"sent_messages"`
	FailedMessages      int64 `json:"failed_messages"`
	ReceivedMessages    int64 `json:"received_messages"`
}

type StatsPeriod string

const (
	PeriodToday StatsPeriod = "today"
	Period7d    StatsPeriod = "7d"
	Period30d   StatsPeriod = "30d"
)

type DayStat struct {
	Date     string `json:"date"`
	Sent     int64  `json:"sent"`
	Failed   int64  `json:"failed"`
	Received int64  `json:"received"`
}

type Stats struct {
	Period   StatsPeriod `json:"period"`
	Timezone string      `json:"timezone"`
	From     time.Time   `json:"from"`
	To       time.Time   `json:"to"`
	Series   []DayStat   `json:"series"`
	Sent     int64       `json:"sent"`
	Failed   int64       `json:"failed"`
	Received int64       `json:"received"`
}

type Activity struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	ResourceID  *string   `json:"resource_id,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type Usage struct {
	Date              string `json:"date"`
	Timezone          string `json:"timezone"`
	OutboundCount     int64  `json:"outbound_count"`
	InboundCount      int64  `json:"inbound_count"`
	OutboundLimit     int64  `json:"outbound_limit"`
	OutboundRemaining int64  `json:"outbound_remaining"`
}
