// main sadece sinyalleri dinler ve uygulamayı başlatır.
// Asıl kurulum internal/app içindedir.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kullanici/device-registry/internal/app"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// SIGINT / SIGTERM gelince ctx iptal edilir -> graceful shutdown başlar.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, log); err != nil {
		log.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}
