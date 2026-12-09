package httpapi

import "net/http"

// HealthService, handler'ın service katmanından ihtiyaç duyduğu metodu tanımlar.
// Interface kullandığım için testlerde gerçek servis yerine sahte bir servis verebiliyorum.
type HealthService interface {
	Message() string
}

// HealthHandler /health endpoint'ini yönetir.
type HealthHandler struct {
	svc HealthService
}

// NewHealthHandler verilen servisle yeni bir HealthHandler oluşturur.
func NewHealthHandler(svc HealthService) *HealthHandler {
	return &HealthHandler{svc: svc}
}

// Health, GET /health isteğine service katmanından gelen mesajı düz metin olarak döner.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(h.svc.Message()))
}
