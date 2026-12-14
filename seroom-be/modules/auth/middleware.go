package auth

import (
	"log"
	"strings"

	"starter-service/database"
	auth_models "starter-service/modules/auth/models"
	"starter-service/types"

	"github.com/gofiber/fiber/v2"
)

func RequireAuth() fiber.Handler {
	return func(c *fiber.Ctx) error {
		header := strings.TrimSpace(c.Get(fiber.HeaderAuthorization))
		if !strings.HasPrefix(header, "Bearer ") {
			return c.Status(fiber.StatusUnauthorized).JSON(types.Response[any]{
				Success: false,
				Message: "Silakan login terlebih dahulu",
			})
		}
		claims, err := ParseToken(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(types.Response[any]{
				Success: false,
				Message: "Sesi tidak valid atau sudah berakhir",
			})
		}

		var user auth_models.User
		result := database.DB.Raw(`SELECT id_user::text AS id_user, username, nama_lengkap,
			COALESCE(email, '') AS email, COALESCE(no_hp, '') AS no_hp, role::text AS role
			FROM users WHERE id_user = ? AND status_data = TRUE`, claims.UserID).Scan(&user)
		if result.Error != nil {
			log.Printf("auth user lookup failed: %v", result.Error)
			return c.Status(fiber.StatusInternalServerError).JSON(types.Response[any]{
				Success: false,
				Message: "Gagal memverifikasi akun",
			})
		}
		if user.ID == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(types.Response[any]{
				Success: false,
				Message: "Akun tidak aktif atau tidak ditemukan",
			})
		}
		c.Locals("authUser", user)
		return c.Next()
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := c.Locals("authUser").(auth_models.User)
		if !ok {
			return c.Status(fiber.StatusUnauthorized).JSON(types.Response[any]{
				Success: false,
				Message: "Silakan login terlebih dahulu",
			})
		}
		for _, role := range roles {
			if user.Role == role {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(types.Response[any]{
			Success: false,
			Message: "Akses ditolak",
		})
	}
}
