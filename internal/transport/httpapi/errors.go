package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/dilsad/device-registry/internal/domain"
)

// Tüm hatalar aynı gövdeyle döner:
// {"error": {"code": "device_limit_reached", "message": "..."}}
type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeDomainError, domain hatasını HTTP koduna çevirir.
func writeDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "device_not_found", err.Error())
	case errors.Is(err, domain.ErrNameTaken):
		writeError(w, http.StatusConflict, "device_name_taken", err.Error())
	case errors.Is(err, domain.ErrLimitReached):
		writeError(w, http.StatusConflict, "device_limit_reached", err.Error())
	default:
		// İç hatanın detayı istemciye sızdırılmaz; loglanır.
		writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
	}
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, errorBody{Error: errorDetail{Code: code, Message: msg}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// Headers are already sent; all we can do is log.
		slog.Error("write json response", "err", err)
	}
}
