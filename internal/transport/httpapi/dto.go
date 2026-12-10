package httpapi

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dilsad/device-registry/internal/domain"
)

// maxNameLength, cihaz adının en fazla kaç karakter olabileceğini belirler.
const maxNameLength = 100

// registerDeviceRequest, POST /orgs/{orgID}/devices isteğinin gövdesidir.
type registerDeviceRequest struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

// normalize baştaki ve sondaki boşlukları temizler.
// " server-01 " ile "server-01" aynı isim sayılsın diye.
func (req *registerDeviceRequest) normalize() {
	req.Name = strings.TrimSpace(req.Name)
	req.Platform = strings.TrimSpace(req.Platform)
}

// validate zorunlu alanları ve uzunluk sınırını kontrol eder.
func (req registerDeviceRequest) validate() error {
	if req.Name == "" {
		return errors.New("name is required")
	}
	if utf8.RuneCountInString(req.Name) > maxNameLength {
		return errors.New("name must be at most 100 characters")
	}
	if req.Platform == "" {
		return errors.New("platform is required")
	}
	return nil
}

// DeviceResponse, API'nin cihaz için döndüğü JSON'dur.
// last_seen_at henüz heartbeat gelmediyse null döner; alan her zaman yanıtta bulunur.
type DeviceResponse struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Platform   string     `json:"platform"`
	Status     string     `json:"status"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// toDeviceResponse domain modelini API yanıtına çevirir.
// Domain modelini doğrudan JSON'a yazmıyorum; böylece veritabanı ya da domain değişse
// bile API'nin dışarıya verdiği şekil sabit kalıyor.
func toDeviceResponse(d domain.Device) DeviceResponse {
	return DeviceResponse{
		ID:         d.ID,
		Name:       d.Name,
		Platform:   d.Platform,
		Status:     string(d.Status),
		LastSeenAt: d.LastSeenAt,
		CreatedAt:  d.CreatedAt,
	}
}

// toDeviceResponses bir cihaz listesini API yanıtına çevirir.
// Liste boşsa null yerine [] dönsün diye nil olmayan bir slice oluşturuyorum.
func toDeviceResponses(devices []domain.Device) []DeviceResponse {
	out := make([]DeviceResponse, 0, len(devices))
	for _, d := range devices {
		out = append(out, toDeviceResponse(d))
	}
	return out
}
