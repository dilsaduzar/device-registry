// Package repository, service.DeviceRepository arayüzünün Postgres implementasyonudur.
package repository

import (
	"context"
	"time"

	"github.com/kullanici/device-registry/internal/domain"
	"github.com/kullanici/device-registry/internal/service"
)

// Derleme zamanında arayüzü karşıladığımızı garanti eder.
var _ service.DeviceRepository = (*DeviceRepository)(nil)

type DeviceRepository struct {
	// pool *pgxpool.Pool  // pgx eklendiğinde
}

func NewDeviceRepository() *DeviceRepository {
	return &DeviceRepository{}
}

// CreateWithinLimit, tek transaction'da çalışır:
//  1. INSERT INTO orgs (id) VALUES ($1) ON CONFLICT DO NOTHING
//  2. SELECT id FROM orgs WHERE id = $1 FOR UPDATE   -- org bazlı kilit
//  3. SELECT count(*) FROM devices WHERE org_id = $1 -- >= limit ise ErrLimitReached
//  4. INSERT INTO devices ... RETURNING id, created_at -- 23505 ise ErrNameTaken
func (r *DeviceRepository) CreateWithinLimit(ctx context.Context, d *domain.Device, limit int) error {
	panic("TODO")
}

func (r *DeviceRepository) ListByOrg(ctx context.Context, orgID string) ([]domain.Device, error) {
	panic("TODO")
}

func (r *DeviceRepository) Get(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	panic("TODO") // pgx.ErrNoRows -> domain.ErrNotFound
}

func (r *DeviceRepository) Delete(ctx context.Context, orgID, deviceID string) error {
	panic("TODO") // RowsAffected == 0 -> domain.ErrNotFound
}

// UPDATE devices SET last_seen_at = now(), status = 'online'
// WHERE org_id = $1 AND id = $2 RETURNING ...
func (r *DeviceRepository) RecordHeartbeat(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	panic("TODO")
}

// UPDATE devices SET status = 'offline'
// WHERE status = 'online' AND last_seen_at < now() - $1::interval
func (r *DeviceRepository) MarkStaleOffline(ctx context.Context, timeout time.Duration) (int64, error) {
	panic("TODO")
}
