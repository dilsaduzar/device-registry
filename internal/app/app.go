// Package app, "composition root"tur: tüm katmanları birbirine burada bağlar.
// Run bir context aldığı için testte servisi başlatıp ctx'i iptal ederek
// graceful shutdown da test edilebilir.
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/kullanici/device-registry/internal/config"
	"github.com/kullanici/device-registry/internal/repository"
	"github.com/kullanici/device-registry/internal/service"
	"github.com/kullanici/device-registry/internal/transport/httpapi"
	"github.com/kullanici/device-registry/internal/transport/worker"
)

// Run, ctx iptal edilene kadar HTTP sunucusunu ve arka plan işini çalıştırır.
func Run(ctx context.Context, log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// TODO: pool := repository.Connect(ctx, cfg.DatabaseURL); repository.Migrate(...)
	repo := repository.NewDeviceRepository()
	svc := service.NewDeviceService(repo, cfg.DeviceLimit)

	// Worker kendi context'iyle çalışır; hata durumunda da durdurabilmek için.
	workerCtx, cancelWorker := context.WithCancel(ctx)
	defer cancelWorker()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		worker.NewOfflineWorker(svc, cfg.WorkerInterval, log).Run(workerCtx)
	}()

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           httpapi.NewRouter(svc),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
		cancelWorker()
		wg.Wait()
		return err
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}
	cancelWorker()
	wg.Wait() // worker'ın bitmesini bekle
	// TODO: pool.Close()
	return nil
}
