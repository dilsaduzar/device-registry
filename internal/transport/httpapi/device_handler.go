package httpapi

import (
	"net/http"

	"github.com/dilsad/device-registry/internal/service"
)

// DeviceHandler cihazlarla ilgili HTTP isteklerini yönetir.
type DeviceHandler struct {
	svc *service.DeviceService
}

// NewDeviceHandler verilen servisle yeni bir DeviceHandler oluşturur.
func NewDeviceHandler(svc *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{svc: svc}
}

// Register yeni bir cihaz kaydeder.
// İstek gövdesindeki JSON'u çözer, servise gönderir ve 201 ile cihazı döner.
func (h *DeviceHandler) Register(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// List organizasyona ait tüm cihazları 200 ile döner.
func (h *DeviceHandler) List(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// Get tek bir cihazı döner. Cihaz bulunamazsa 404 döner.
func (h *DeviceHandler) Get(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// Delete cihazı siler ve 204 döner. Cihaz bulunamazsa 404 döner.
func (h *DeviceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// Heartbeat cihazın heartbeat'ini kaydeder ve güncel cihazı 200 ile döner.
// Cihaz bulunamazsa 404 döner.
func (h *DeviceHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}
