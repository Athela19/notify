package device

var StatusOptions = []string{
	"connected",
	"disconnected",
	"pending",
	"qr_pending",
	"connecting",
	"logged_out",
	"suspended",
	"error",
}

func AllowedActionsFor(status string) []string {
	switch status {
	case "connected":
		return []string{"disconnect", "logout", "deactivate", "delete"}
	case "disconnected":
		return []string{"connect", "reconnect", "logout", "deactivate", "delete"}
	case "suspended":
		return []string{"activate", "delete"}
	case "pending", "logged_out", "error":
		return []string{"connect", "delete"}
	case "connecting", "qr_pending":
		return []string{"connect", "delete"}
	default:
		return []string{"delete"}
	}
}
