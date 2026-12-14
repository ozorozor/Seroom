package routes

import (
	"starter-frontend/middleware"
	dashboard_controllers "starter-frontend/modules/dashboard/controllers"

	"github.com/gofiber/fiber/v2"
)

func DashboardRoutes(app *fiber.App) {
	dashboard := app.Group("/dashboard", middleware.RequireSession())

	dashboard.Get("/", dashboard_controllers.IndexDashboard)
}
