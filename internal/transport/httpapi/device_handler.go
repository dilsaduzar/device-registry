package httpapi

import (
	"context"
	"net/http"

	"github.com/dilsad/device-registry/internal/domain"
	"github.com/dilsad/device-registry/internal/service"
)

// DeviceService, handler'ın service katmanından ihtiyaç duyduğu metotları tanımlar.
// Interface kullandığım için testlerde gerçek servis yerine sahte bir servis verebiliyorum.
// *service.DeviceService bu interface'i karşılıyor.
type DeviceService interface {
	Register(ctx context.Context, cmd service.RegisterCommand) (*domain.Device, error)
	List(ctx context.Context, orgID string) ([]domain.Device, error)
	Get(ctx context.Context, orgID, deviceID string) (*domain.Device, error)
	Delete(ctx context.Context, orgID, deviceID string) error
	Heartbeat(ctx context.Context, orgID, deviceID string) (*domain.Device, error)
}

// DeviceHandler cihazlarla ilgili HTTP isteklerini yönetir.
// Görevi sadece HTTP: isteği okumak, servisi çağırmak ve yanıtı yazmak.
// İş kuralları service ve repository katmanında.
type DeviceHandler struct {
	svc DeviceService
}

// NewDeviceHandler verilen servisle yeni bir DeviceHandler oluşturur.
func NewDeviceHandler(svc DeviceService) *DeviceHandler {
	return &DeviceHandler{svc: svc}
}

// Register yeni bir cihaz kaydeder.
// İstek gövdesindeki JSON'u çözer ve doğrular, servise gönderir ve 201 ile cihazı döner.
func (h *DeviceHandler) Register(w http.ResponseWriter, r *http.Request) {
	orgID := r.PathValue("orgID")

	var req registerDeviceRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, err.Error())
		return
	}
	req.normalize()
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, codeInvalidRequest, err.Error())
		return
	}

	device, err := h.svc.Register(r.Context(), service.RegisterCommand{
		OrgID:    orgID,
		Name:     req.Name,
		Platform: req.Platform,
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	// Yeni oluşan kaynağın adresini Location başlığında veriyorum (REST alışkanlığı).
	w.Header().Set("Location", "/orgs/"+orgID+"/devices/"+device.ID)
	writeJSON(w, http.StatusCreated, toDeviceResponse(*device))
}

// List organizasyona ait tüm cihazları 200 ile döner.
// Org'un hiç cihazı yoksa boş liste ([]) döner.
func (h *DeviceHandler) List(w http.ResponseWriter, r *http.Request) {
	devices, err := h.svc.List(r.Context(), r.PathValue("orgID"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toDeviceResponses(devices))
}

// Get tek bir cihazı döner. Cihaz bulunamazsa 404 döner.
func (h *DeviceHandler) Get(w http.ResponseWriter, r *http.Request) {
	device, err := h.svc.Get(r.Context(), r.PathValue("orgID"), r.PathValue("deviceID"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toDeviceResponse(*device))
}

// Delete cihazı siler ve 204 döner. Cihaz bulunamazsa 404 döner.
func (h *DeviceHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), r.PathValue("orgID"), r.PathValue("deviceID")); err != nil {
		writeServiceError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Heartbeat cihazın heartbeat'ini kaydeder ve güncel cihazı 200 ile döner.
// Cihaz bulunamazsa 404 döner.
func (h *DeviceHandler) Heartbeat(w http.ResponseWriter, r *http.Request) {
	device, err := h.svc.Heartbeat(r.Context(), r.PathValue("orgID"), r.PathValue("deviceID"))
	if err != nil {
		writeServiceError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toDeviceResponse(*device))
}
