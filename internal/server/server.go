package server

import (
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

// New membuat aplikasi Fiber dengan middleware pencatatan request menggunakan Zap
// dan endpoint GET /health yang mengembalikan status kesehatan dalam format JSON.
//
// Parameters:
//   - logger: logger Zap untuk mencatat method, path, status, dan durasi request.
//
// Returns:
//   - *fiber.App: aplikasi Fiber yang telah dikonfigurasi.
func New(logger *zap.Logger) *fiber.App {
	app := fiber.New()

	app.Use(func(c fiber.Ctx) error {
		started := time.Now()
		err := c.Next()
		logger.Info("HTTP request",
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", time.Since(started)),
		)
		return err
	})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	return app
}
