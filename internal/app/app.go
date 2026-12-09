package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/dilsad/device-registry/internal/service"
	"github.com/dilsad/device-registry/internal/transport/httpapi"
	"github.com/kullanici/device-registry/internal/service"
)

// Run starts the HTTP server and blocks until ctx is cancelled or the
// server fails. On cancellation it shuts down gracefully.
func Run(ctx context.Context) error {
	addr := getenv("HTTP_ADDR", ":8080")
	//deviceLimit := getenv("DEVICE_LIMIT", "5")

	// Bağımlılıkları içten dışa doğru oluşturuyoruz: service -> handler -> router.
	healthService := service.NewHealthService()
	//deviceService := service.NewDeviceService(ctx, repo, deviceLimit)
	healthHandler := httpapi.NewHealthHandler(healthService)

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewRouter(healthHandler),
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

	// database'i kapat
	return srv.Shutdown(shutdownCtx)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
