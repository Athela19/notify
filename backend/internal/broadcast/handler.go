package broadcast

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
	"notifwa/internal/media"
	"notifwa/internal/messaging"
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

type createBody struct {
	DeviceID    string   `json:"device_id"`
	Name        string   `json:"name"`
	Text        string   `json:"text"`
	Recipients  []string `json:"recipients"`
	ScheduledAt string   `json:"scheduled_at"`
}

type updateBody struct {
	Name        *string `json:"name"`
	Text        *string `json:"text"`
	ScheduledAt *string `json:"scheduled_at"`
}

func parseScheduledAt(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, invalid("scheduled_at", "Jadwal tidak valid.")
	}
	return &parsed, nil
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	in := CreateInput{RequestID: httpapi.RequestIDFrom(r.Context())}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
		if err := r.ParseMultipartForm(20 << 20); err != nil {
			h.fail(w, r, invalid("file", "File terlalu besar atau tidak valid."))
			return
		}
		in.DeviceID = strings.TrimSpace(r.FormValue("device_id"))
		in.Name = strings.TrimSpace(r.FormValue("name"))
		in.Text = r.FormValue("text")
		scheduledAt, perr := parseScheduledAt(r.FormValue("scheduled_at"))
		if perr != nil {
			h.fail(w, r, perr)
			return
		}
		in.ScheduledAt = scheduledAt
		recipientsRaw := strings.TrimSpace(r.FormValue("recipients"))
		if recipientsRaw != "" {
			if strings.HasPrefix(recipientsRaw, "[") {
				_ = json.Unmarshal([]byte(recipientsRaw), &in.Recipients)
			} else {
				in.Recipients = parseRecipientLines(recipientsRaw)
			}
		}
		if f, fh, err := r.FormFile("csv"); err == nil && fh != nil {
			defer f.Close()
			data, readErr := io.ReadAll(io.LimitReader(f, 2<<20))
			if readErr != nil {
				h.fail(w, r, invalid("csv", "CSV tidak bisa dibaca."))
				return
			}
			in.Recipients = append(in.Recipients, parseCSV(string(data))...)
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
		var body createBody
		if !h.decode(w, r, &body) {
			return
		}
		in.DeviceID = body.DeviceID
		in.Name = body.Name
		in.Text = body.Text
		in.Recipients = body.Recipients
		scheduledAt, perr := parseScheduledAt(body.ScheduledAt)
		if perr != nil {
			h.fail(w, r, perr)
			return
		}
		in.ScheduledAt = scheduledAt
	}

	b, err := h.svc.Create(r.Context(), user, tenant, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	auditAction := "broadcast.create"
	if b.Status == "scheduled" {
		auditAction = "broadcast.schedule"
	}
	audit.BestEffort(r.Context(), h.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, auditAction, "broadcast", b.ID))
	httpapi.WriteData(w, http.StatusAccepted, map[string]any{"broadcast": b}, nil)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	items, meta, err := h.svc.List(r.Context(), user, tenant.ID, ListFilter{
		DeviceID: strings.TrimSpace(q.Get("device_id")),
		Status:   strings.TrimSpace(q.Get("status")),
		Q:        strings.TrimSpace(q.Get("q")),
		Page:     queryInt(q.Get("page"), 1),
		PerPage:  queryInt(q.Get("per_page"), 10),
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"broadcasts": items}, meta)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Get(r.Context(), user, tenant.ID, r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"broadcast": b}, nil)
}

func (h *Handler) recipients(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	page := queryInt(q.Get("page"), 1)
	if page < 1 {
		page = 1
	}
	perPage := queryInt(q.Get("per_page"), 50)
	if perPage < 1 || perPage > 100 {
		perPage = 50
	}
	items, meta, err := h.svc.Recipients(r.Context(), user, tenant.ID, r.PathValue("id"), RecipientFilter{
		Status: strings.TrimSpace(q.Get("status")),
		Q:      strings.TrimSpace(q.Get("q")),
		Limit:  perPage,
		Offset: (page - 1) * perPage,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpapi.WriteData(w, http.StatusOK, map[string]any{"recipients": items}, meta)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	var body updateBody
	if !h.decode(w, r, &body) {
		return
	}
	in := UpdateInput{Name: body.Name, Text: body.Text}
	if body.ScheduledAt != nil {
		parsed, err := parseScheduledAt(*body.ScheduledAt)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		if parsed == nil {
			h.fail(w, r, invalid("scheduled_at", "Jadwal tidak valid."))
			return
		}
		in.ScheduledAt = parsed
	}
	b, err := h.svc.UpdateSchedule(r.Context(), user, tenant.ID, r.PathValue("id"), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	audit.BestEffort(r.Context(), h.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, "broadcast.schedule_update", "broadcast", b.ID))
	httpapi.WriteData(w, http.StatusOK, map[string]any{"broadcast": b}, nil)
}

func (h *Handler) cancel(w http.ResponseWriter, r *http.Request) {
	user, tenant, ok := h.actor(w, r)
	if !ok {
		return
	}
	b, err := h.svc.Cancel(r.Context(), user, tenant.ID, r.PathValue("id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	audit.BestEffort(r.Context(), h.log, h.svc.pool, auditmeta.Entry(r, tenant.ID, "broadcast.cancel", "broadcast", b.ID))
	httpapi.WriteData(w, http.StatusOK, map[string]any{"broadcast": b}, nil)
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
	r.Body = http.MaxBytesReader(w, r.Body, 2<<20)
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
	var msgValidation messaging.ValidationError
	var tooMany TooManyRecipientsError
	switch {
	case errors.As(err, &validation):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali data Anda."
		details = make([]any, 0, len(validation.Fields))
		for _, f := range validation.Fields {
			details = append(details, f)
		}
	case errors.As(err, &msgValidation):
		status, code, message = http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Periksa kembali data Anda."
		details = make([]any, 0, len(msgValidation.Fields))
		for _, f := range msgValidation.Fields {
			details = append(details, f)
		}
	case errors.Is(err, ErrEmailNotVerified):
		status, code, message = http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email Anda belum diverifikasi. Verifikasi dulu ya."
	case errors.Is(err, ErrDeviceNotConnected):
		status, code, message = http.StatusConflict, "DEVICE_NOT_CONNECTED", "Perangkat yang dipilih belum terhubung."
	case errors.As(err, &tooMany):
		status, code, message = http.StatusUnprocessableEntity, "TOO_MANY_RECIPIENTS", fmt.Sprintf("Maksimal %d penerima per siaran.", tooMany.Limit)
	case errors.Is(err, ErrTooManyRecipients):
		status, code, message = http.StatusUnprocessableEntity, "TOO_MANY_RECIPIENTS", "Maksimal 500 penerima per siaran."
	case errors.Is(err, ErrNoRecipients):
		status, code, message = http.StatusUnprocessableEntity, "NO_RECIPIENTS", "Tambahkan minimal satu nomor penerima."
	case errors.Is(err, ErrQueueLimit):
		status, code, message = http.StatusTooManyRequests, "QUEUE_LIMIT_EXCEEDED", "Antrean pesan sudah penuh. Coba lagi nanti."
	case errors.Is(err, ErrInvalidState):
		status, code, message = http.StatusUnprocessableEntity, "INVALID_STATE", "Siaran ini tidak bisa diubah atau dibatalkan."
	case errors.Is(err, ErrNotFound):
		status, code, message = http.StatusNotFound, "NOT_FOUND", "Data yang dicari tidak ditemukan."
	case errors.Is(err, media.ErrTooLarge):
		status, code, message = http.StatusUnprocessableEntity, "MEDIA_TOO_LARGE", "Ukuran file maksimal 16 MB."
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
	h.log.Log(r.Context(), level, "broadcast request failed",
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
