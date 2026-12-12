package meta

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/meta", guard.Session(h.get))
	return guard.Wrap(mux)
}
