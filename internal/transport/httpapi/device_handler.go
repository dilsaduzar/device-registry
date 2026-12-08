package httpapi

import (
	"net/http"

	"github.com/kullanici/device-registry/internal/service"
)

type DeviceHandler struct {
	svc *service.DeviceService
}

// Register: JSON'u çöz -> service.RegisterCommand -> svc.Register -> 201 + DeviceResponse
func (h *DeviceHandler) Register(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// List: 200 + []DeviceResponse
func (h *DeviceHandler) List(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// Get: 200 veya 404
func (h *DeviceHandler) Get(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// Delete: 204 veya 404
func (h *DeviceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}

// Heartbeat: 200 + güncel DeviceResponse veya 404
func (h *DeviceHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotImplemented, "not_implemented", "TODO")
}
