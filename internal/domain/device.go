// Package domain, uygulamanın çekirdeğidir.
// Hiçbir pakete (HTTP, Postgres, config) bağımlı değildir.
package domain

import "time"

type Status string

const (
	StatusOnline  Status = "online"
	StatusOffline Status = "offline"
)

// HeartbeatTimeout: bu süre içinde heartbeat gelmeyen cihaz offline sayılır (iş kuralı 3).
const HeartbeatTimeout = 60 * time.Second

type Device struct {
	ID         string
	OrgID      string
	Name       string
	Platform   string
	Status     Status
	LastSeenAt *time.Time // ilk heartbeat'e kadar nil
	CreatedAt  time.Time
}

// NewDevice, yeni bir cihaz oluşturur ve alanları doğrular.
// Varsayım: yeni cihaz offline başlar, ilk heartbeat ile online olur.
func NewDevice(orgID, name, platform string) (*Device, error) {
	// TODO: boşluk temizleme, boş alan ve uzunluk kontrolü -> ErrInvalidInput
	return &Device{
		OrgID:    orgID,
		Name:     name,
		Platform: platform,
		Status:   StatusOffline,
	}, nil
}
