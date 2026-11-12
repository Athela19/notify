package messaging

var statusRank = map[string]int{
	"queued":     1,
	"processing": 2,
	"sent":       3,
	"delivered":  4,
	"read":       5,
	"failed":     90,
	"cancelled":  91,
	"received":   1,
}

func canAdvance(from, to string) bool {
	if from == to {
		return false
	}
	if from == "failed" || from == "cancelled" {
		return false
	}
	a, okA := statusRank[from]
	b, okB := statusRank[to]
	if !okA || !okB {
		return false
	}
	if to == "failed" || to == "cancelled" {
		return a < statusRank["sent"]
	}
	return b > a
}
