package middleware

import (
	"encoding/json"

	"starter-frontend/types"

	"github.com/gofiber/fiber/v2"
)

func RequireSession() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Cookies("seroom_token") == "" {
			return c.Redirect("/login")
		}
		response, err := CallServiceAPI(c, "GET", "/auth/me", nil, nil)
		if err != nil || response.StatusCode != fiber.StatusOK || !response.Success {
			c.ClearCookie("seroom_token")
			return c.Redirect("/login")
		}
		var user types.User
		if err := decodeData(response.Data, &user); err != nil {
			return c.Status(fiber.StatusBadGateway).SendString("Data sesi dari service tidak valid")
		}
		c.Locals("CurrentUser", user)
		return c.Next()
	}
}

func RequireRoles(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals("CurrentUser").(types.User)
		if !ok {
			return c.Redirect("/login")
		}
		for _, role := range roles {
			if user.Role == role {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).Render("modules/layouts/error/404", fiber.Map{
			"Titleapp": "Seroom",
			"message":  "Akses ditolak. Role akun ini tidak memiliki izin untuk halaman tersebut.",
		})
	}
}

func decodeData(raw []byte, target interface{}) error {
	return json.Unmarshal(raw, target)
}
