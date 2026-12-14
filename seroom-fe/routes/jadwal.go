package routes

import (
	"starter-frontend/middleware"
	jadwal_controllers "starter-frontend/modules/jadwal/controllers"

	"github.com/gofiber/fiber/v2"
)

func JadwalRoutes(app *fiber.App) {
	session := app.Group("/", middleware.RequireSession())
	session.Get("/jadwal", jadwal_controllers.Index)
	session.Get("/jadwal/booking", middleware.RequireRoles("Admin", "Dosen", "Mahasiswa"), jadwal_controllers.BookingPage)
	session.Post("/jadwal/booking", middleware.RequireRoles("Admin", "Dosen", "Mahasiswa"), jadwal_controllers.Book)
	session.Post("/jadwal/:id/batal", middleware.RequireRoles("Admin", "Staff", "Dosen", "Mahasiswa"), jadwal_controllers.Cancel)
}
