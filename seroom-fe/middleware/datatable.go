package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
)

type DatatableMiddleware struct{}

func (m *DatatableMiddleware) Handle(c *fiber.Ctx) error {
	search := strings.TrimSpace(c.Query("search"))
	if len(search) > 50 {
		return c.Status(fiber.StatusBadRequest).SendString("Search query too long")
	}
	return c.Next()
}
