package main

import (
	"log"
	"net"

	"github.com/Service-Ride-Project/serviceride-backend/internal/config"
	"github.com/Service-Ride-Project/serviceride-backend/internal/logging"
	"github.com/Service-Ride-Project/serviceride-backend/internal/server"

	"go.uber.org/zap"
)

// main memuat konfigurasi dan logger, membangun aplikasi Fiber, lalu menjalankan server API.
// Kegagalan konfigurasi atau inisialisasi logger dicatat melalui logger standar, sedangkan
// kegagalan server dicatat melalui Zap.
//
// Parameters:
//   - Tidak ada.
//
// Returns:
//   - Tidak ada.
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	logger, err := logging.New(cfg.AppEnv)
	if err != nil {
		log.Fatalf("initialize logger: %v", err)
	}
	defer func() { _ = logger.Sync() }()

	app := server.New(logger)
	address := net.JoinHostPort("0.0.0.0", cfg.Port)
	logger.Info("starting API server", zap.String("address", address), zap.String("environment", cfg.AppEnv))
	if err := app.Listen(address); err != nil {
		logger.Fatal("API server stopped unexpectedly", zap.Error(err))
	}
}
