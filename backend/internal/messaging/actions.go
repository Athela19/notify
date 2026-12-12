package messaging

var StatusOptions = []string{
	"queued",
	"processing",
	"sent",
	"delivered",
	"read",
	"failed",
	"received",
}

func AllowedActionsFor(status, direction string) []string {
	if direction == "outbound" && status == "failed" {
		return []string{"resend", "hide"}
	}
	return []string{"hide"}
}

func annotateMessage(m *Message) {
	m.AllowedActions = AllowedActionsFor(m.Status, m.Direction)
}
