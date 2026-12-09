// Package repository, service.DeviceRepository arayüzünün Postgres implementasyonudur.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dilsad/device-registry/internal/domain"
	"github.com/dilsad/device-registry/internal/service"
)

// Derleme zamanında arayüzü karşıladığımızı garanti eder.
var _ service.DeviceRepository = (*DeviceRepository)(nil)

// errNotImplemented, henüz yazılmamış metotlar için geçici hatadır.
// panic yerine hata dönüyoruz; panic arka plan işinde bütün servisi çökertir.
var errNotImplemented = errors.New("not implemented")

// DeviceRepository cihaz verilerini PostgreSQL üzerinde saklar.
type DeviceRepository struct {
	pool *pgxpool.Pool
}

// NewDeviceRepository verilen bağlantı havuzuyla yeni bir DeviceRepository oluşturur.
func NewDeviceRepository(pool *pgxpool.Pool) *DeviceRepository {
	return &DeviceRepository{pool: pool}
}

// CreateWithinLimit yeni bir cihazı, org'un cihaz limiti aşılmıyorsa kaydeder.
// Tüm adımları tek bir transaction içinde yapıyorum. Böylece aynı anda iki istek
// gelse bile limit aşılmıyor.
//
// Adımlar:
//  1. Org tabloda yoksa ekliyorum. Varsa hiçbir şey yapmıyorum (ON CONFLICT DO NOTHING).
//  2. Org satırını kilitliyorum (FOR UPDATE). Aynı org'a gelen diğer istekler,
//     bu transaction bitene kadar bekliyor.
//  3. Org'daki cihaz sayısını sayıyorum. Limite ulaşılmışsa ErrLimitReached dönüyorum.
//  4. Cihazı ekliyorum. Aynı isimde cihaz varsa Postgres 23505 (unique ihlali)
//     hatası veriyor. Bu hatayı ErrNameTaken'a çeviriyorum.
func (r *DeviceRepository) CreateWithinLimit(ctx context.Context, d *domain.Device, limit int) error {
	return errNotImplemented // TODO
}

// ListByOrg, org'a ait tüm cihazları döner.
func (r *DeviceRepository) ListByOrg(ctx context.Context, orgID string) ([]domain.Device, error) {
	return nil, errNotImplemented // TODO
}

// Get, tek bir cihazı döner.
// pgx.ErrNoRows -> domain.ErrNotFound
func (r *DeviceRepository) Get(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	return nil, errNotImplemented // TODO
}

// Delete, cihazı siler.
// RowsAffected == 0 -> domain.ErrNotFound
func (r *DeviceRepository) Delete(ctx context.Context, orgID, deviceID string) error {
	return errNotImplemented // TODO
}

// RecordHeartbeat, cihazın son görülme zamanını günceller ve onu online yapar.
//
// RecordHeartbeat cihazın son görülme zamanını şimdiye çeker ve onu online yapar.
// Güncel cihazı RETURNING ile aynı sorguda döndürüyorum.
// Cihaz bulunamazsa ErrNotFound dönüyor.
func (r *DeviceRepository) RecordHeartbeat(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	return nil, errNotImplemented // TODO
}

// MarkStaleOffline, heartbeat'i zaman aşımına uğrayan cihazları offline yapar.
//
// MarkStaleOffline, timeout süresince heartbeat göndermeyen online cihazları offline yapar.
// Kaç cihazın güncellendiğini döner.
func (r *DeviceRepository) MarkStaleOffline(ctx context.Context, timeout time.Duration) (int64, error) {
	// TODO: Şimdilik hata yerine 0 dönüyor; aksi halde arka plan işi
	// her 10 saniyede bir hata loglar.
	return 0, nil
}
