package httpapi

import (
	"time"

	"github.com/kullanici/device-registry/internal/domain"
)

type RegisterDeviceRequest struct {
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

type DeviceResponse struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Platform   string     `json:"platform"`
	Status     string     `json:"status"`
	LastSeenAt *time.Time `json:"last_seen_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func toResponse(d domain.Device) DeviceResponse {
	return DeviceResponse{
		ID:         d.ID,
		Name:       d.Name,
		Platform:   d.Platform,
		Status:     string(d.Status),
		LastSeenAt: d.LastSeenAt,
		CreatedAt:  d.CreatedAt,
	}
}
