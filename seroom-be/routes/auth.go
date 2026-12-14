package routes

import (
	auth "starter-service/modules/auth"
	auth_controllers "starter-service/modules/auth/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupAuthRoutes(app *fiber.App) {
	authRoutes := app.Group("/auth")
	authRoutes.Post("/login", auth_controllers.Login)
	authRoutes.Get("/me", auth.RequireAuth(), auth_controllers.Me)
	authRoutes.Post("/logout", auth.RequireAuth(), auth_controllers.Logout)

	users := app.Group("/users", auth.RequireAuth(), auth.RequireRole("Admin"))
	users.Get("/", auth_controllers.ListUsers)
	users.Post("/", auth_controllers.CreateUser)
	users.Put("/:id", auth_controllers.UpdateUser)
	users.Delete("/:id", auth_controllers.DeleteUser)
}
