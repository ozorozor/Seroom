package auth_controllers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"starter-frontend/middleware"
	"starter-frontend/types"

	"github.com/gofiber/fiber/v2"
)

func LoginPage(c *fiber.Ctx) error {
	if c.Cookies("seroom_token") != "" {
		return c.Redirect("/dashboard")
	}
	return c.Render("modules/auth/views/login", fiber.Map{
		"Title": "Masuk",
		"Error": c.Query("error"),
	})
}

func Login(c *fiber.Ctx) error {
	username := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")
	if username == "" || password == "" {
		return c.Status(fiber.StatusBadRequest).Render("modules/auth/views/login", fiber.Map{
			"Title": "Masuk",
			"Error": "Username dan password wajib diisi.",
		})
	}

	response, err := middleware.CallServiceAPI(c, http.MethodPost, "/auth/login", nil, map[string]string{
		"username": username,
		"password": password,
	})
	if err != nil {
		return c.Status(fiber.StatusBadGateway).Render("modules/auth/views/login", fiber.Map{
			"Title": "Masuk",
			"Error": "Service login tidak dapat dihubungi.",
		})
	}
	if response.StatusCode != fiber.StatusOK || !response.Success {
		return c.Status(fiber.StatusUnauthorized).Render("modules/auth/views/login", fiber.Map{
			"Title": "Masuk",
			"Error": response.Message,
		})
	}
	var data types.LoginData
	if err := json.Unmarshal(response.Data, &data); err != nil || data.Token == "" {
		return c.Status(fiber.StatusBadGateway).Render("modules/auth/views/login", fiber.Map{
			"Title": "Masuk",
			"Error": "Balasan login dari service tidak valid.",
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "seroom_token",
		Value:    data.Token,
		Path:     "/",
		HTTPOnly: true,
		Secure:   c.Protocol() == "https",
		SameSite: "Lax",
		Expires:  time.Now().Add(12 * time.Hour),
		MaxAge:   12 * 60 * 60,
	})
	return c.Redirect("/dashboard")
}

func Logout(c *fiber.Ctx) error {
	c.ClearCookie("seroom_token")
	return c.Redirect("/")
}
