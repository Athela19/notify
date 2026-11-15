package messaging

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/messages", guard.Session(guard.CSRF(h.send)))
	mux.HandleFunc("GET /api/v1/messages", guard.Session(h.list))
	mux.HandleFunc("GET /api/v1/messages/page", guard.Session(h.listPage))
	mux.HandleFunc("GET /api/v1/messages/{id}", guard.Session(h.get))
	mux.HandleFunc("GET /api/v1/messages/{id}/media", guard.Session(h.media))
	mux.HandleFunc("POST /api/v1/messages/{id}/resend", guard.Session(guard.CSRF(h.resend)))
	mux.HandleFunc("GET /api/v1/conversations", guard.Session(h.listConversations))
	mux.HandleFunc("GET /api/v1/conversations/page", guard.Session(h.listConversationsPage))
	mux.HandleFunc("GET /api/v1/conversations/{id}/messages", guard.Session(h.convMessages))
	mux.HandleFunc("POST /api/v1/conversations/{id}/messages", guard.Session(guard.CSRF(h.reply)))
	mux.HandleFunc("POST /api/v1/conversations/{id}/read", guard.Session(guard.CSRF(h.markRead)))
	return guard.Wrap(mux)
}
