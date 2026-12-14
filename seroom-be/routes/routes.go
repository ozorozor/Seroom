package routes

import (
	"starter-service/database"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "message": "Service berjalan"})
	})

	// Health check — proses hidup (tidak menyentuh database)
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// Readiness — cek koneksi database
	app.Get("/readyz", func(c *fiber.Ctx) error {
		sqlDB, err := database.DB.DB()
		if err == nil {
			err = sqlDB.Ping()
		}
		if err != nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"ready": false, "error": err.Error()})
		}
		return c.JSON(fiber.Map{"ready": true})
	})

	// TODO (magang): pasang middleware global di sini kalau perlu (mis. auth).

	SetupAuthRoutes(app)
	SetupMasterRoutes(app)
	SetupJadwalRoutes(app)

	// TODO (magang): daftarkan routes modul baru di sini, mis. SetupNamaModulRoutes(app)
}
