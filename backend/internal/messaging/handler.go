package messaging

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
	"notifwa/internal/media"
	"notifwa/internal/platform/auditmeta"
	"notifwa/internal/platform/httpapi"
)

type Handler struct {
	svc *Service
	log *slog.Logger
}

func NewHandler(svc *Service, log *slog.Logger) *Handler {
	return &Handler{svc: svc, log: log}
}

type sendBody struct {
	DeviceID           string `json:"device_id"`
	To                 string `json:"to"`
	Text               string `json:"text"`
	ClientReference    string `json:"client_reference"`
	IdempotencyKeyBody string `json:"idempotency_key"`
}

type replyBody struct {
	Text string `json:"text"`
}

func (h *Handler) send(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	in := SendInput{
		IdempotencyKey: strings.TrimSpace(r.Header.Get("Idempotency-Key")),
		RequestID:      httpapi.RequestIDFrom(r.Context()),
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, media.MaxBytes+1<<20)
		if err := r.ParseMultipartForm(media.MaxBytes + 1<<20); err != nil {
			h.fail(w, r, invalid("file", "File terlalu besar atau tidak valid."))
			return
		}
		in.DeviceID = strings.TrimSpace(r.FormValue("device_id"))
		in.To = strings.TrimSpace(r.FormValue("to"))
		in.Text = r.FormValue("text")
		in.ClientReference = strings.TrimSpace(r.FormValue("client_reference"))
		if in.IdempotencyKey == "" {
			in.IdempotencyKey = strings.TrimSpace(r.FormValue("idempotency_key"))
		}
		if _, fh, err := r.FormFile("file"); err == nil && fh != nil {
			path, mime, name, saveErr := media.SaveUpload(tenant.ID, fh)
			if saveErr != nil {
				h.fail(w, r, saveErr)
				return
			}
			in.MediaPath = path
			in.MediaMIME = mime
			in.MediaName = name
		}
	} else {
		var body sendBody
		if !h.decode(w, r, &body) {
			return
		}
		in.DeviceID = body.DeviceID
		in.To = body.To
		in.Text = body.Text
		in.ClientReference = body.ClientReference
		if in.IdempotencyKey == "" {
			in.IdempotencyKey = strings.TrimSpace(body.IdempotencyKeyBody)
		}
	}
	msg, err := h.svc.Send(r.Context(), user, tenant, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	audit.BestEffort(r.Context(), h.svc.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, "message.send", "message", msg.ID))
	httpapi.WriteData(w, http.StatusAccepted, map[string]any{"message": msg}, nil)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	f := ListFilter{
		DeviceID:  strings.TrimSpace(q.Get("device_id")),
		ContactID: strings.TrimSpace(q.Get("contact_id")),
		Direction: strings.TrimSpace(q.Get("direction")),
		Status:    strings.TrimSpace(q.Get("status")),
		Search:    strings.TrimSpace(q.Get("q")),
		Cursor:    strings.TrimSpace(q.Get("cursor")),
		Limit:     queryInt(q.Get("limit"), 50),
	}
	if v := strings.TrimSpace(q.Get("from")); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.From = &t
		}
	}
	if v := strings.TrimSpace(q.Get("to")); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.To = &t
		}
	}
	msgs, meta, err := h.svc.List(r.Context(), user, tenant.ID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"messages": msgs}, meta)
}

func (h *Handler) listPage(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	f := ListFilter{
		DeviceID:  strings.TrimSpace(q.Get("device_id")),
		ContactID: strings.TrimSpace(q.Get("contact_id")),
		Direction: strings.TrimSpace(q.Get("direction")),
		Status:    strings.TrimSpace(q.Get("status")),
		Search:    strings.TrimSpace(q.Get("q")),
		Page:      queryInt(q.Get("page"), 1),
		PerPage:   queryInt(q.Get("per_page"), 50),
	}
	if v := strings.TrimSpace(q.Get("from")); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.From = &t
		}
	}
	if v := strings.TrimSpace(q.Get("to")); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.To = &t
		}
	}
	msgs, meta, err := h.svc.ListPage(r.Context(), user, tenant.ID, f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"messages": msgs}, meta)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	msg, events, err := h.svc.Get(r.Context(), user, tenant.ID, r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"message": msg, "status_events": events}, nil)
}

func (h *Handler) resend(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	msg, err := h.svc.Resend(r.Context(), user, tenant, r.PathValue("id"), httpapi.RequestIDFrom(r.Context()))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	audit.BestEffort(r.Context(), h.svc.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, "message.resend", "message", msg.ID))
	httpapi.WriteData(w, http.StatusAccepted, map[string]any{"message": msg}, nil)
}

func (h *Handler) hide(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	if err := h.svc.Hide(r.Context(), user, tenant.ID, r.PathValue("id")); err != nil {
		h.fail(w, r, err)
		return
	}
	audit.BestEffort(r.Context(), h.svc.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, "message.hide", "message", r.PathValue("id")))
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listConversations(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	items, meta, err := h.svc.ListConversations(
		r.Context(), user, tenant.ID,
		strings.TrimSpace(q.Get("device_id")),
		strings.TrimSpace(q.Get("q")),
		strings.TrimSpace(q.Get("cursor")),
		queryInt(q.Get("limit"), 50),
	)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"conversations": items}, meta)
}

func (h *Handler) listConversationsPage(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	items, meta, err := h.svc.ListConversationsPage(
		r.Context(), user, tenant.ID,
		strings.TrimSpace(q.Get("device_id")),
		strings.TrimSpace(q.Get("q")),
		queryInt(q.Get("page"), 1),
		queryInt(q.Get("per_page"), 50),
	)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"conversations": items}, meta)
}

func (h *Handler) convMessages(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	msgs, meta, err := h.svc.ConvMessages(
		r.Context(), user, tenant.ID, r.PathValue("id"),
		strings.TrimSpace(q.Get("cursor")),
		queryInt(q.Get("limit"), 50),
	)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"messages": msgs}, meta)
}

func (h *Handler) reply(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	in := ReplyInput{RequestID: httpapi.RequestIDFrom(r.Context())}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, media.MaxBytes+1<<20)
		if err := r.ParseMultipartForm(media.MaxBytes + 1<<20); err != nil {
			h.fail(w, r, invalid("file", "File terlalu besar atau tidak valid."))
			return
		}
		in.Text = r.FormValue("text")
		if _, fh, err := r.FormFile("file"); err == nil && fh != nil {
			path, mimeType, name, saveErr := media.SaveUpload(tenant.ID, fh)
			if saveErr != nil {
				h.fail(w, r, saveErr)
				return
			}
			in.MediaPath = path
			in.MediaMIME = mimeType
			in.MediaName = name
		}
	} else {
		var body replyBody
		if !h.decode(w, r, &body) {
			return
		}
		in.Text = body.Text
	}
	msg, err := h.svc.Reply(r.Context(), user, tenant, r.PathValue("id"), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	audit.BestEffort(r.Context(), h.svc.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, "message.reply", "message", msg.ID))
	httpapi.WriteData(w, http.StatusAccepted, map[string]any{"message": msg}, nil)
}

func (h *Handler) media(w http.ResponseWriter, r *http.Request) {
	_, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	file, err := h.svc.Media(r.Context(), tenant.ID, r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	f, info, err := media.Open(tenant.ID, file.Path)
	if err != nil {
		if errors.Is(err, media.ErrNotFound) || errors.Is(err, media.ErrInvalidPath) {
			h.fail(w, r, ErrNotFound)
			return
		}
		h.fail(w, r, err)
		return
	}
	defer f.Close()

	contentType := file.MIME
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("Content-Disposition", media.FormatDisposition(media.CanInline(contentType), file.Name))
	http.ServeContent(w, r, file.Name, info.ModTime(), f)
}

func (h *Handler) markRead(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	if err := h.svc.MarkRead(r.Context(), user, tenant.ID, r.PathValue("id")); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) actor(w http.ResponseWriter, r *http.Request) (auth.User, auth.Tenant, bool) {
	user, ok := auth.UserFrom(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return auth.User{}, auth.Tenant{}, false
	}
	tenant, ok := auth.TenantFrom(r.Context())
	if !ok {
		httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
		return auth.User{}, auth.Tenant{}, false
	}
	return user, tenant, true
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		h.logFailure(r, http.StatusBadRequest, "INVALID_BODY", err)
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Data yang dikirim belum bisa diproses. Coba periksa kembali.")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		h.logFailure(r, http.StatusBadRequest, "INVALID_BODY", err)
		httpapi.WriteError(w, r, http.StatusBadRequest, "INVALID_BODY", "Data yang dikirim belum bisa diproses. Coba periksa kembali.")
		return false
	}
	return true
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	status, code, message := http.StatusInternalServerError, "INTERNAL_ERROR", httpapi.GenericFailure
	var details []any
	var validation ValidationError
	switch {
	case errors.As(err, &validation):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali data Anda."
		details = make([]any, 0, len(validation.Fields))
		for _, f := range validation.Fields {
			details = append(details, f)
		}
	case errors.Is(err, ErrEmailNotVerified):
		status, code, message = http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email Anda belum diverifikasi. Verifikasi dulu ya."
	case errors.Is(err, ErrDeviceNotConnected):
		status, code, message = http.StatusConflict, "DEVICE_NOT_CONNECTED", "Perangkat yang dipilih belum terhubung."
	case errors.Is(err, ErrQueueLimit):
		status, code, message = http.StatusTooManyRequests, "QUEUE_LIMIT_EXCEEDED", "Antrean pesan sudah penuh. Coba lagi nanti."
	case errors.Is(err, ErrIdempotencyReuse):
		status, code, message = http.StatusUnprocessableEntity, "IDEMPOTENCY_KEY_REUSED", "Idempotency-Key sudah dipakai untuk permintaan berbeda."
	case errors.Is(err, ErrIdempotencyBusy):
		status, code, message = http.StatusConflict, "IDEMPOTENCY_IN_PROGRESS", "Permintaan dengan kunci yang sama masih diproses."
	case errors.Is(err, ErrMessageTooLong):
		status, code, message = http.StatusUnprocessableEntity, "MESSAGE_TOO_LONG", "Pesan terlalu panjang."
	case errors.Is(err, media.ErrTooLarge):
		status, code, message = http.StatusUnprocessableEntity, "MEDIA_TOO_LARGE", "Ukuran file maksimal 16 MB."
	case errors.Is(err, ErrInvalidState):
		status, code, message = http.StatusUnprocessableEntity, "INVALID_STATE", "Aksi ini belum bisa dilakukan untuk status pesan saat ini."
	case errors.Is(err, ErrNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "Data yang dicari tidak ditemukan."
	case errors.Is(err, media.ErrStorage):
		status, code, message = http.StatusServiceUnavailable, "MEDIA_STORAGE_UNAVAILABLE", "Penyimpanan file sedang bermasalah. Coba lagi nanti atau hubungi admin."
	case errors.Is(err, auth.ErrUnauthorized):
		status, code, message = http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi."
	}
	h.logFailure(r, status, code, err)
	httpapi.WriteError(w, r, status, code, message, details...)
}

func (h *Handler) logFailure(r *http.Request, status int, code string, err error) {
	level := slog.LevelInfo
	if status >= 500 {
		level = slog.LevelError
	} else if status == 401 || status == 403 {
		level = slog.LevelWarn
	}
	h.log.Log(r.Context(), level, "messaging request failed",
		"request_id", httpapi.RequestIDFrom(r.Context()),
		"method", r.Method,
		"path", r.URL.Path,
		"ip", httpapi.ClientIP(r),
		"status", status,
		"code", code,
		"error", err,
	)
}

func queryInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}
