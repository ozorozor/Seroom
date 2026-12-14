package auth_controllers

import (
	"log"
	"strings"

	"starter-service/database"
	middleware "starter-service/middlewares"
	auth "starter-service/modules/auth"
	auth_models "starter-service/modules/auth/models"
	"starter-service/types"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type loginUser struct {
	auth_models.User
	PasswordHash string `gorm:"column:password"`
}

func Login(c *fiber.Ctx) error {
	var form auth_models.LoginForm
	if err := c.BodyParser(&form); err != nil {
		return respond(c, fiber.StatusBadRequest, false, "Data login tidak valid", nil)
	}
	form.Username = strings.TrimSpace(form.Username)
	if form.Username == "" || form.Password == "" {
		return respond(c, fiber.StatusBadRequest, false, "Username dan password wajib diisi", nil)
	}

	var user loginUser
	result := database.DB.Raw(`SELECT id_user::text AS id_user, username, password,
		nama_lengkap, COALESCE(email, '') AS email, COALESCE(no_hp, '') AS no_hp,
		role::text AS role FROM users
		WHERE username = ? AND status_data = TRUE`, form.Username).Scan(&user)
	if result.Error != nil {
		log.Printf("auth login query failed: %v", result.Error)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal memproses login", nil)
	}
	if user.ID == "" || !middleware.CheckPasswordHash(form.Password, user.PasswordHash) {
		return respond(c, fiber.StatusUnauthorized, false, "Username atau password salah", nil)
	}

	token, err := auth.CreateToken(user.User)
	if err != nil {
		log.Printf("create auth token failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal membuat sesi login", nil)
	}
	return respond(c, fiber.StatusOK, true, "Login berhasil", fiber.Map{
		"token": token,
		"user":  user.User,
	})
}

func Me(c *fiber.Ctx) error {
	return respond(c, fiber.StatusOK, true, "Success", c.Locals("authUser"))
}

func Logout(c *fiber.Ctx) error {
	return respond(c, fiber.StatusOK, true, "Logout berhasil", nil)
}

func ListUsers(c *fiber.Ctx) error {
	var users []auth_models.User
	err := database.DB.Raw(`SELECT id_user::text AS id_user, username, nama_lengkap,
		COALESCE(email, '') AS email, COALESCE(no_hp, '') AS no_hp, role::text AS role
		FROM users WHERE status_data = TRUE ORDER BY nama_lengkap`).Scan(&users).Error
	if err != nil {
		log.Printf("list users failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal mengambil daftar user", nil)
	}
	return respond(c, fiber.StatusOK, true, "Success", users)
}

func CreateUser(c *fiber.Ctx) error {
	var form auth_models.UserForm
	if err := c.BodyParser(&form); err != nil {
		return respond(c, fiber.StatusBadRequest, false, "Data user tidak valid", nil)
	}
	form.Username = strings.TrimSpace(form.Username)
	form.NamaLengkap = strings.TrimSpace(form.NamaLengkap)
	form.Role = strings.TrimSpace(form.Role)
	if form.Username == "" || form.Password == "" || form.NamaLengkap == "" || !validRole(form.Role) {
		return respond(c, fiber.StatusBadRequest, false, "Username, password, nama, dan role yang valid wajib diisi", nil)
	}
	if len(form.Username) > 50 || len(form.NamaLengkap) > 150 || len(form.Email) > 150 ||
		len(form.NoHP) > 20 || len(form.Password) < 8 || len(form.Password) > 72 {
		return respond(c, fiber.StatusBadRequest, false, "Data user tidak valid; password harus 8-72 byte", nil)
	}
	hash, err := middleware.HashPassword(form.Password)
	if err != nil {
		return respond(c, fiber.StatusInternalServerError, false, "Gagal mengamankan password", nil)
	}
	var user auth_models.User
	err = database.DB.Raw(`INSERT INTO users (username, password, nama_lengkap, email, no_hp, role)
		VALUES (?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?)
		RETURNING id_user::text AS id_user, username, nama_lengkap,
			COALESCE(email, '') AS email, COALESCE(no_hp, '') AS no_hp, role::text AS role`,
		form.Username, hash, form.NamaLengkap, strings.TrimSpace(form.Email),
		strings.TrimSpace(form.NoHP), form.Role).Scan(&user).Error
	if err != nil {
		if database.ErrorCode(err) == "23505" {
			return respond(c, fiber.StatusConflict, false, "Username sudah digunakan", nil)
		}
		log.Printf("create user failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal membuat user", nil)
	}
	return respond(c, fiber.StatusCreated, true, "User berhasil dibuat", user)
}

func UpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return respond(c, fiber.StatusBadRequest, false, "ID user tidak valid", nil)
	}
	var form auth_models.UserForm
	if err := c.BodyParser(&form); err != nil {
		return respond(c, fiber.StatusBadRequest, false, "Data user tidak valid", nil)
	}
	form.Username = strings.TrimSpace(form.Username)
	form.NamaLengkap = strings.TrimSpace(form.NamaLengkap)
	form.Role = strings.TrimSpace(form.Role)
	if form.Username == "" || form.NamaLengkap == "" || !validRole(form.Role) ||
		len(form.Username) > 50 || len(form.NamaLengkap) > 150 || len(form.Email) > 150 || len(form.NoHP) > 20 ||
		(form.Password != "" && (len(form.Password) < 8 || len(form.Password) > 72)) {
		return respond(c, fiber.StatusBadRequest, false, "Data user atau role tidak valid", nil)
	}

	updates := map[string]interface{}{
		"username":     form.Username,
		"nama_lengkap": form.NamaLengkap,
		"email":        nullableString(form.Email),
		"no_hp":        nullableString(form.NoHP),
		"role":         form.Role,
	}
	if form.Password != "" {
		hash, err := middleware.HashPassword(form.Password)
		if err != nil {
			return respond(c, fiber.StatusInternalServerError, false, "Gagal mengamankan password", nil)
		}
		updates["password"] = hash
	}
	result := database.DB.Table("users").Where("id_user = ? AND status_data = TRUE", id.String()).Updates(updates)
	if result.Error != nil {
		if database.ErrorCode(result.Error) == "23505" {
			return respond(c, fiber.StatusConflict, false, "Username sudah digunakan", nil)
		}
		log.Printf("update user failed: %v", result.Error)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal memperbarui user", nil)
	}
	if result.RowsAffected == 0 {
		return respond(c, fiber.StatusNotFound, false, "User tidak ditemukan", nil)
	}
	return respond(c, fiber.StatusOK, true, "User berhasil diperbarui", nil)
}

func DeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return respond(c, fiber.StatusBadRequest, false, "ID user tidak valid", nil)
	}
	current := c.Locals("authUser").(auth_models.User)
	if current.ID == id.String() {
		return respond(c, fiber.StatusBadRequest, false, "Akun yang sedang digunakan tidak dapat dinonaktifkan", nil)
	}

	var target auth_models.User
	result := database.DB.Raw(`SELECT id_user::text AS id_user, role::text AS role
		FROM users WHERE id_user = ? AND status_data = TRUE`, id.String()).Scan(&target)
	if result.Error != nil {
		log.Printf("lookup user to disable failed: %v", result.Error)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal memeriksa user", nil)
	}
	if target.ID == "" {
		return respond(c, fiber.StatusNotFound, false, "User tidak ditemukan", nil)
	}
	if target.Role == "Admin" {
		var admins int64
		err := database.DB.Raw(`SELECT COUNT(*) FROM users
			WHERE role = 'Admin' AND status_data = TRUE`).Scan(&admins).Error
		if err != nil {
			log.Printf("count active admins failed: %v", err)
			return respond(c, fiber.StatusInternalServerError, false, "Gagal memeriksa administrator", nil)
		}
		if admins <= 1 {
			return respond(c, fiber.StatusConflict, false, "Administrator aktif terakhir tidak dapat dinonaktifkan", nil)
		}
	}
	if err := database.DB.Exec(`UPDATE users SET status_data = FALSE WHERE id_user = ?`, id.String()).Error; err != nil {
		log.Printf("disable user failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal menonaktifkan user", nil)
	}
	return respond(c, fiber.StatusOK, true, "User berhasil dinonaktifkan", nil)
}

func validRole(role string) bool {
	return role == "Admin" || role == "Dosen" || role == "Mahasiswa" || role == "Staff"
}

func nullableString(value string) interface{} {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	return value
}

func respond(c *fiber.Ctx, status int, success bool, message string, data interface{}) error {
	return c.Status(status).JSON(types.Response[any]{
		Success: success,
		Message: message,
		Data:    data,
	})
}
