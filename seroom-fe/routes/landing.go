package routes

import "github.com/gofiber/fiber/v2"

func LandingRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Render("modules/dashboard/views/index", fiber.Map{
			"Title": "Seroom",
		}, c.Locals("Landing").(string))
	})
}
