package routes

import (
	"starter-frontend/middleware"
	master_controllers "starter-frontend/modules/master/controllers"

	"github.com/gofiber/fiber/v2"
)

func MasterRoutes(app *fiber.App) {
	admin := []fiber.Handler{middleware.RequireSession(), middleware.RequireRoles("Admin")}

	users := app.Group("/users", admin...)
	users.Get("/", master_controllers.IndexUsers)
	users.Post("/simpan", master_controllers.SaveUser)
	users.Post("/:id/hapus", master_controllers.DeleteUser)

	prodi := app.Group("/program-studi", admin...)
	prodi.Get("/", master_controllers.IndexProdi)
	prodi.Post("/simpan", master_controllers.SaveProdi)
	prodi.Post("/:id/hapus", master_controllers.DeleteProdi)

	jenis := app.Group("/jenis-kegiatan", admin...)
	jenis.Get("/", master_controllers.IndexJenis)
	jenis.Post("/simpan", master_controllers.SaveJenis)
	jenis.Post("/:id/hapus", master_controllers.DeleteJenis)

	ruang := app.Group("/ruang", admin...)
	ruang.Get("/", master_controllers.IndexRuang)
	ruang.Post("/simpan", master_controllers.SaveRuang)
	ruang.Post("/:id/hapus", master_controllers.DeleteRuang)
}
