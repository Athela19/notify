package broadcast

var StatusOptions = []string{
	"scheduled",
	"queued",
	"running",
	"completed",
	"cancelled",
	"failed",
	"draft",
}

func AllowedActionsFor(status string) []string {
	switch status {
	case "scheduled":
		return []string{"edit_schedule", "cancel"}
	case "queued", "running":
		return []string{"cancel"}
	default:
		return []string{}
	}
}

func annotate(b *Broadcast) {
	b.AllowedActions = AllowedActionsFor(b.Status)
}
