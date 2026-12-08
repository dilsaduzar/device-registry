// Package service, use case'leri (iş akışlarını) içerir.
// Sadece domain'e bağımlıdır; HTTP ya da SQL bilmez.
package service

import (
	"context"

	"github.com/kullanici/device-registry/internal/domain"
)

type DeviceService struct {
	repo        DeviceRepository
	deviceLimit int
}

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

// MarkStaleOffline, arka plan işi tarafından periyodik çağrılır.
func (s *DeviceService) MarkStaleOffline(ctx context.Context) (int64, error) {
	return s.repo.MarkStaleOffline(ctx, domain.HeartbeatTimeout)
}
