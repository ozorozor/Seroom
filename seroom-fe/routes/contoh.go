package routes

import (
	contoh_controllers "starter-frontend/modules/contoh/controllers"

	"github.com/gofiber/fiber/v2"
)

// ContohRoutes — template routes satu modul. Salin file ini untuk modul baru.
func ContohRoutes(app *fiber.App) {
	contoh := app.Group("/contoh")

	contoh.Get("/", contoh_controllers.IndexContoh)

	// TODO (magang): tambahkan route lain, mis.
	// contoh.Get("/add", contoh_controllers.AddContoh)
	// contoh.Post("/submit", middleware.ValidateForm(&contoh_models.ContohForm{}), contoh_controllers.SubmitContoh)
	// contoh.Get("/edit/:id", contoh_controllers.EditContoh)
	// contoh.Delete("/delete/:id", contoh_controllers.HapusContoh)
}
