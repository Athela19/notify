package httpapi

import (
	"encoding/json"
	"net/http"
)

const GenericFailure = "Ada gangguan server, silakan hubungi admin."

type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details []any  `json:"details"`
}

type ErrorResponse struct {
	Success   bool      `json:"success"`
	Error     ErrorBody `json:"error"`
	RequestID string    `json:"request_id"`
}

type SuccessResponse struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
	Meta    any  `json:"meta"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteData(w http.ResponseWriter, status int, data, meta any) {
	WriteJSON(w, status, SuccessResponse{Success: true, Data: data, Meta: meta})
}

func WriteError(w http.ResponseWriter, r *http.Request, status int, code, message string, details ...any) {
	if details == nil {
		details = []any{}
	}
	WriteJSON(w, status, ErrorResponse{
		Success:   false,
		Error:     ErrorBody{Code: code, Message: message, Details: details},
		RequestID: RequestIDFrom(r.Context()),
	})
}
