// Package service, use case'leri (iş akışlarını) içerir.
// Sadece domain'e bağımlıdır; HTTP ya da SQL bilmez.
// Package service, use case'leri (iş akışlarını) içerir.
// Sadece domain'e bağımlıdır; HTTP ya da SQL bilmez.
package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/dilsad/device-registry/internal/domain"
)

type DeviceService struct {
	repo        DeviceRepository
	deviceLimit int
}

// NewDeviceService yeni bir DeviceService oluşturur.
// Veritabanını bilmez; veriye sadece repository üzerinden ulaşır.
func NewDeviceService(repo DeviceRepository, deviceLimit int) *DeviceService {
	return &DeviceService{repo: repo, deviceLimit: deviceLimit}
}

func (s *DeviceService) Register(ctx context.Context, cmd RegisterCommand) (*domain.Device, error) {
	d, err := domain.NewDevice(cmd.OrgID, cmd.Name, cmd.Platform)
	if err != nil {
		return nil, err
	}
	if err := s.repo.CreateWithinLimit(ctx, d, s.deviceLimit); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *DeviceService) List(ctx context.Context, orgID string) ([]domain.Device, error) {
	return s.repo.ListByOrg(ctx, orgID)
}

func (s *DeviceService) Get(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	return s.repo.Get(ctx, orgID, deviceID)
}

func (s *DeviceService) Delete(ctx context.Context, orgID, deviceID string) error {
	return s.repo.Delete(ctx, orgID, deviceID)
}

func (s *DeviceService) Heartbeat(ctx context.Context, orgID, deviceID string) (*domain.Device, error) {
	return s.repo.RecordHeartbeat(ctx, orgID, deviceID)
}

// MarkStaleOffline, son heartbeat'i zaman aşımını geçen cihazları offline yapar.
func (s *DeviceService) MarkStaleOffline(ctx context.Context) (int64, error) {
	return s.repo.MarkStaleOffline(ctx, domain.HeartbeatTimeout)
}

// RunOfflineWorker, belirli aralıklarla heartbeat'i kesilen cihazları offline yapar.
// ctx iptal edilene kadar çalışır, bu yüzden ayrı bir goroutine'de başlatılmalı.
func (s *DeviceService) RunOfflineWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	slog.Info("offline worker started", "interval", interval)

	for {
		select {
		case <-ctx.Done():
			slog.Info("offline worker stopped")
			return
		case <-ticker.C:
			n, err := s.MarkStaleOffline(ctx)
			if err != nil {
				// Kapanma sırasında gelen context hatasını loglamaya gerek yok.
				if ctx.Err() != nil {
					return
				}
				slog.Error("mark stale devices offline", "err", err)
				continue
			}
			if n > 0 {
				slog.Info("devices marked offline", "count", n)
			}
		}
	}
}
