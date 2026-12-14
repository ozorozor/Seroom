package routes

import (
	"os"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// File statis (CSS, JS, gambar)
	app.Static("/landing", "./assets/landing")
	app.Static("/assets", "./assets/main")

	// Nama layout & nama aplikasi yang dipakai semua controller
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("Landing", "modules/layouts/landing/index")
		c.Locals("Main", "modules/layouts/main/index")
		c.Locals("Titleapp", appName())
		return c.Next()
	})

	LandingRoutes(app)
	AuthRoutes(app)
	DashboardRoutes(app)
	MasterRoutes(app)
	JadwalRoutes(app)

	// 404 — harus paling akhir
	app.All("*", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).Render("modules/layouts/error/404", fiber.Map{
			"message":  "Halaman tidak ditemukan.",
			"Titleapp": appName(),
		})
	})
}

func appName() string {
	if n := os.Getenv("APP_NAME"); n != "" {
		return n
	}
	return "Nama Aplikasi"
}
