package middleware

import (
	"github.com/gofiber/fiber/v2"
)

// SetFlashError menyimpan pesan error di cookie
func SetFlashError(c *fiber.Ctx, message string) {
	c.Cookie(&fiber.Cookie{
		Name:  "flash_error",
		Value: message,
		Path:  "/",
	})
}

// SetFlashSuccess menyimpan pesan sukses di cookie
func SetFlashSuccess(c *fiber.Ctx, message string) {
	c.Cookie(&fiber.Cookie{
		Name:  "flash_success",
		Value: message,
		Path:  "/",
	})
}
