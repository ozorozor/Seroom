package routes

import (
	auth_controllers "starter-frontend/modules/auth/controllers"

	"github.com/gofiber/fiber/v2"
)

func AuthRoutes(app *fiber.App) {
	app.Get("/login", auth_controllers.LoginPage)
	app.Post("/login", auth_controllers.Login)
	app.Get("/logout", auth_controllers.Logout)
}
