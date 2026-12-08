// Package worker, arka plan işidir. HTTP gibi bir "giriş noktası" olduğu için
// transport katmanında durur; kendi iş mantığı yoktur, sadece service'i çağırır.
package worker

import (
	"context"
	"log/slog"
	"time"

	"github.com/kullanici/device-registry/internal/service"
)

type OfflineWorker struct {
	svc      *service.DeviceService
	interval time.Duration
	log      *slog.Logger
}

func NewOfflineWorker(svc *service.DeviceService, interval time.Duration, log *slog.Logger) *OfflineWorker {
	return &OfflineWorker{svc: svc, interval: interval, log: log}
}

// Run, ctx iptal edilene kadar çalışır (graceful shutdown için).
func (w *OfflineWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			w.log.Info("offline worker stopped")
			return
		case <-ticker.C:
			n, err := w.svc.MarkStaleOffline(ctx)
			if err != nil {
				w.log.Error("mark stale offline failed", "err", err)
				continue
			}
			if n > 0 {
				w.log.Info("devices marked offline", "count", n)
			}
		}
	}
}
