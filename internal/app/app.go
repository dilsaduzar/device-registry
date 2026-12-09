package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dilsad/device-registry/internal/repository"
	"github.com/dilsad/device-registry/internal/service"
	"github.com/dilsad/device-registry/internal/transport/httpapi"
)

// Run servisi başlatır ve ctx iptal edilene ya da sunucu hata verene kadar bekler.
// Kapanırken sırasıyla HTTP sunucusunu, arka plan işini ve veritabanı bağlantısını kapatır.
func Run(ctx context.Context) error {
	addr := getenv("HTTP_ADDR", ":8080")

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}

	deviceLimit, err := getenvInt("DEVICE_LIMIT", 5)
	if err != nil {
		return err
	}

	// Veritabanı bağlantı havuzunu aç.
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("create db pool: %w", err)
	}
	defer pool.Close() // en son kapanır

	// pgxpool.New bağlantıyı hemen kurmaz; DB'ye gerçekten ulaşabildiğimizi baştan kontrol ediyoruz.
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	// Bağımlılıkları içten dışa doğru oluşturuyoruz: repository -> service -> handler -> router.
	deviceRepo := repository.NewDeviceRepository(pool)
	deviceService := service.NewDeviceService(deviceRepo, deviceLimit)
	healthService := service.NewHealthService()

	healthHandler := httpapi.NewHealthHandler(healthService)
	deviceHandler := httpapi.NewDeviceHandler(deviceService)
	// Arka plan işini başlat ve kapanırken bitmesini bekle.
	workerCtx, stopWorker := context.WithCancel(ctx)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		deviceService.RunOfflineWorker(workerCtx, 10*time.Second)
	}()
	// Bu defer pool.Close'dan önce çalışır, böylece worker DB kapanmadan durur.
	defer func() {
		stopWorker()
		wg.Wait()
	}()

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewRouter(healthHandler, deviceHandler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("http server listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getenvInt sayısal bir ortam değişkenini okur; boşsa varsayılan değeri döner.
func getenvInt(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", key, v)
	}
	return n, nil
}
