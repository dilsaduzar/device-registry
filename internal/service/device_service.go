// Package service, use case'leri (iş akışlarını) içerir.
// Sadece domain'e bağımlıdır; HTTP ya da SQL bilmez.
package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/dilsad/device-registry/internal/domain"
)

type DeviceService struct {
	repo        DeviceRepository
	deviceLimit int
}

func NewDeviceService(ctx context.Context, repo DeviceRepository, deviceLimit int) *DeviceService {

	d := &DeviceService{repo: repo, deviceLimit: deviceLimit, db: db}

	// todo: her 10 saniye'de bir cihazlarin heartbeat last_seen'lerine bak
	// eger last_seen'ler 60 saniyeden fazla ise, cihaz heartbeat gondermemis demek
	// status'unu offline olarak isaretle
	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for {
			select {
			case t := <-ticker.C:
				fmt.Println("Checking devices at", t)
				d.MarkStaleOffline(ctx)
			case <-ctx.Done():
				slog.Info("background worker closed")
				return
			}
		}
	}()

	return d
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

// MarkStaleOffline, arka plan işi tarafından periyodik çağrılır.
func (s *DeviceService) MarkStaleOffline(ctx context.Context) (int64, error) {
	return s.repo.MarkStaleOffline(ctx, domain.HeartbeatTimeout)
}
