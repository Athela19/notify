package messaging

import (
	"log/slog"
	"net/http"

	"notifwa/internal/auth"
)

func NewHTTP(svc *Service, guard *auth.Guard, log *slog.Logger) http.Handler {
	h := NewHandler(svc, log)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/messages", guard.SessionOrKey(guard.Scope("messages:send", guard.CSRF(h.send))))
	mux.HandleFunc("GET /api/v1/messages", guard.SessionOrKey(guard.Scope("messages:read", h.list)))
	mux.HandleFunc("GET /api/v1/messages/page", guard.SessionOrKey(guard.Scope("messages:read", h.listPage)))
	mux.HandleFunc("GET /api/v1/messages/{id}", guard.SessionOrKey(guard.Scope("messages:read", h.get)))
	mux.HandleFunc("GET /api/v1/messages/{id}/media", guard.SessionOrKey(guard.Scope("messages:read", h.media)))
	mux.HandleFunc("DELETE /api/v1/messages/{id}", guard.Session(guard.CSRF(h.hide)))
	mux.HandleFunc("POST /api/v1/messages/{id}/resend", guard.Session(guard.CSRF(h.resend)))
	mux.HandleFunc("GET /api/v1/conversations", guard.SessionOrKey(guard.Scope("messages:read", h.listConversations)))
	mux.HandleFunc("GET /api/v1/conversations/page", guard.SessionOrKey(guard.Scope("messages:read", h.listConversationsPage)))
	mux.HandleFunc("GET /api/v1/conversations/{id}/messages", guard.SessionOrKey(guard.Scope("messages:read", h.convMessages)))
	mux.HandleFunc("POST /api/v1/conversations/{id}/messages", guard.SessionOrKey(guard.Scope("messages:send", guard.CSRF(h.reply))))
	mux.HandleFunc("POST /api/v1/conversations/{id}/read", guard.Session(guard.CSRF(h.markRead)))
	return guard.Wrap(mux)
}
