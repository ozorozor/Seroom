package routes

import (
	auth "starter-service/modules/auth"
	master_controllers "starter-service/modules/master/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupMasterRoutes(app *fiber.App) {
	master := app.Group("/master", auth.RequireAuth())

	prodi := master.Group("/program-studi")
	prodi.Get("/", master_controllers.ListProdi)
	prodiAdmin := prodi.Group("", auth.RequireRole("Admin"))
	prodiAdmin.Post("/", master_controllers.CreateProdi)
	prodiAdmin.Put("/:id", master_controllers.UpdateProdi)
	prodiAdmin.Delete("/:id", master_controllers.DeleteProdi)

	jenis := master.Group("/jenis-kegiatan")
	jenis.Get("/", master_controllers.ListJenisKegiatan)
	jenisAdmin := jenis.Group("", auth.RequireRole("Admin"))
	jenisAdmin.Post("/", master_controllers.CreateJenisKegiatan)
	jenisAdmin.Put("/:id", master_controllers.UpdateJenisKegiatan)
	jenisAdmin.Delete("/:id", master_controllers.DeleteJenisKegiatan)

	ruang := master.Group("/ruang")
	ruang.Get("/", master_controllers.ListRuang)
	ruangAdmin := ruang.Group("", auth.RequireRole("Admin"))
	ruangAdmin.Post("/", master_controllers.CreateRuang)
	ruangAdmin.Put("/:id", master_controllers.UpdateRuang)
	ruangAdmin.Delete("/:id", master_controllers.DeleteRuang)
}
