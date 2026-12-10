package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/dilsad/device-registry/internal/domain"
)

// Hata yanıtlarında kullanılan kodlar. İstemci mesaja değil bu koda bakarak karar verebilir.
const (
	codeInvalidRequest = "invalid_request"
	codeNotFound       = "not_found"
	codeNameTaken      = "name_taken"
	codeLimitReached   = "device_limit_reached"
	codeInternal       = "internal_error"
)

// errorResponse bütün hata yanıtlarının ortak gövdesidir:
//
//	{"error": {"code": "not_found", "message": "device not found"}}
type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError tutarlı bir hata gövdesi yazar.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}

// writeServiceError, service katmanından gelen hatayı uygun HTTP yanıtına çevirir.
// Domain hatalarını HTTP kodlarına tek bir yerde eşliyorum; handler'lar bunu tekrar yazmıyor.
// Beklenmeyen hatalarda gerçek hatayı sadece logluyorum, istemciye genel bir mesaj dönüyorum;
// veritabanı ayrıntıları dışarı sızmasın diye.
func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, codeNotFound, "device not found")
	case errors.Is(err, domain.ErrNameTaken):
		writeError(w, http.StatusConflict, codeNameTaken, "a device with this name already exists in the organization")
	case errors.Is(err, domain.ErrLimitReached):
		writeError(w, http.StatusConflict, codeLimitReached, "organization has reached its device limit")
	default:
		slog.ErrorContext(r.Context(), "unexpected error", "method", r.Method, "path", r.URL.Path, "err", err)
		writeError(w, http.StatusInternalServerError, codeInternal, "internal server error")
	}
}
