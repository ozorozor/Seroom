package dashboard_controllers

import (
	"encoding/json"
	"net/http"

	"starter-frontend/middleware"
	"starter-frontend/types"

	"github.com/gofiber/fiber/v2"
)

func IndexDashboard(c *fiber.Ctx) error {
	today, err := middleware.CallServiceAPI(c, http.MethodGet, "/dashboard/ruangan-hari-ini", nil, nil)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString("Service dashboard tidak dapat dihubungi: " + err.Error())
	}
	if today.StatusCode != fiber.StatusOK || !today.Success {
		return c.Status(fiber.StatusBadGateway).SendString(today.Message)
	}
	live, err := middleware.CallServiceAPI(c, http.MethodGet, "/dashboard/ruangan-live", nil, nil)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString("Service dashboard tidak dapat dihubungi: " + err.Error())
	}
	if live.StatusCode != fiber.StatusOK || !live.Success {
		return c.Status(fiber.StatusBadGateway).SendString(live.Message)
	}
	var todayData []types.Schedule
	var liveData []types.DashboardRoom
	if err := json.Unmarshal(today.Data, &todayData); err != nil {
		return c.Status(fiber.StatusBadGateway).SendString("Data jadwal hari ini dari service tidak valid")
	}
	if err := json.Unmarshal(live.Data, &liveData); err != nil {
		return c.Status(fiber.StatusBadGateway).SendString("Data status ruang dari service tidak valid")
	}
	user := c.Locals("CurrentUser").(types.User)
	return c.Render("modules/dashboard/views/index", fiber.Map{
		"Title":       "Dashboard",
		"CurrentUser": user,
		"Today":       todayData,
		"Live":        liveData,
	}, c.Locals("Main").(string))
}
