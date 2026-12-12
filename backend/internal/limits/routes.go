package limits

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewHTTP(svc *Service, pool *pgxpool.Pool, log *slog.Logger, actor ActorFunc, wrap, csrfWrap func(http.HandlerFunc) http.HandlerFunc) http.Handler {
	h := NewHandler(svc, pool, log, actor)
	mux := http.NewServeMux()
	identity := func(next http.HandlerFunc) http.HandlerFunc { return next }
	if wrap == nil {
		wrap = identity
	}
	if csrfWrap == nil {
		csrfWrap = identity
	}
	mux.HandleFunc("GET /api/v1/admin/settings", wrap(h.getGlobal))
	mux.HandleFunc("PATCH /api/v1/admin/settings", wrap(csrfWrap(h.patchGlobal)))
	mux.HandleFunc("PATCH /api/v1/admin/tenants/{id}/settings", wrap(csrfWrap(h.patchTenant)))
	return mux
}
