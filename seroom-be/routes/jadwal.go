package routes

import (
	auth "starter-service/modules/auth"
	jadwal_controllers "starter-service/modules/jadwal/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupJadwalRoutes(app *fiber.App) {
	jadwal := app.Group("/jadwal", auth.RequireAuth())
	jadwal.Get("/", jadwal_controllers.List)
	jadwal.Post("/", auth.RequireRole("Admin", "Dosen", "Mahasiswa"), jadwal_controllers.Book)
	jadwal.Post("/:id/batal", auth.RequireRole("Admin", "Staff", "Dosen", "Mahasiswa"), jadwal_controllers.Cancel)

	dashboard := app.Group("/dashboard", auth.RequireAuth())
	dashboard.Get("/ruangan-hari-ini", jadwal_controllers.Today)
	dashboard.Get("/ruangan-live", jadwal_controllers.Live)
}
