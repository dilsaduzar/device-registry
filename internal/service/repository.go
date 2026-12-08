package service

import (
	"context"
	"time"

	"github.com/kullanici/device-registry/internal/domain"
)

// DeviceRepository, service'in ihtiyaç duyduğu veri erişim arayüzüdür.
// Go geleneğine göre arayüzü kullanan taraf (service) tanımlar;
// implementasyonu repository paketi yazar. Böylece service, Postgres'i bilmez.
type DeviceRepository interface {
	// CreateWithinLimit, org'daki cihaz sayısı limitin altındaysa cihazı ekler.
	// Sayım ve ekleme atomik olmalıdır (eşzamanlı isteklerde limit aşılmamalı).
	// Dönebilecek hatalar: domain.ErrLimitReached, domain.ErrNameTaken.
	CreateWithinLimit(ctx context.Context, d *domain.Device, limit int) error

	ListByOrg(ctx context.Context, orgID string) ([]domain.Device, error)
	Get(ctx context.Context, orgID, deviceID string) (*domain.Device, error)
	Delete(ctx context.Context, orgID, deviceID string) error

	// RecordHeartbeat, last_seen_at'i şimdiye çeker ve status'u online yapar.
	RecordHeartbeat(ctx context.Context, orgID, deviceID string) (*domain.Device, error)

	// MarkStaleOffline, timeout'tan uzun süredir heartbeat göndermeyen
	// online cihazları offline yapar ve kaç cihazın güncellendiğini döner.
	MarkStaleOffline(ctx context.Context, timeout time.Duration) (int64, error)
}
