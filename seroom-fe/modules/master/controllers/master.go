package master_controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	master_models "starter-frontend/modules/master/models"
	"starter-frontend/types"

	"github.com/gofiber/fiber/v2"
)

func IndexUsers(c *fiber.Ctx) error {
	users, err := master_models.List[types.User](c, "/users/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	return render(c, "modules/users/views/index", "Pengguna", fiber.Map{"Users": users})
}

func SaveUser(c *fiber.Ctx) error {
	body := map[string]string{
		"username":     value(c, "username"),
		"password":     c.FormValue("password"),
		"nama_lengkap": value(c, "nama_lengkap"),
		"email":        value(c, "email"),
		"no_hp":        value(c, "no_hp"),
		"role":         value(c, "role"),
	}
	method, path := http.MethodPost, "/users/"
	if id := value(c, "id"); id != "" {
		method, path = http.MethodPut, path+id
	}
	return master_models.RedirectWithMessage(c, "/users", master_models.Submit(c, method, path, body))
}

func DeleteUser(c *fiber.Ctx) error {
	path := "/users/" + c.Params("id")
	return master_models.RedirectWithMessage(c, "/users", master_models.Submit(c, http.MethodDelete, path, nil))
}

func IndexProdi(c *fiber.Ctx) error {
	data, err := master_models.List[types.Prodi](c, "/master/program-studi/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	return render(c, "modules/programstudi/views/index", "Program Studi", fiber.Map{"Rows": data})
}

func SaveProdi(c *fiber.Ctx) error {
	body := map[string]string{
		"kode_prodi":         value(c, "kode_prodi"),
		"nama_program_studi": value(c, "nama_program_studi"),
	}
	method, path := http.MethodPost, "/master/program-studi/"
	if id := value(c, "id"); id != "" {
		method, path = http.MethodPut, path+id
	}
	return master_models.RedirectWithMessage(c, "/program-studi", master_models.Submit(c, method, path, body))
}

func DeleteProdi(c *fiber.Ctx) error {
	path := "/master/program-studi/" + c.Params("id")
	return master_models.RedirectWithMessage(c, "/program-studi", master_models.Submit(c, http.MethodDelete, path, nil))
}

func IndexJenis(c *fiber.Ctx) error {
	data, err := master_models.List[types.JenisKegiatan](c, "/master/jenis-kegiatan/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	return render(c, "modules/jeniskegiatan/views/index", "Jenis Kegiatan", fiber.Map{"Rows": data})
}

func SaveJenis(c *fiber.Ctx) error {
	body := map[string]string{
		"nama_jenis_kegiatan": value(c, "nama_jenis_kegiatan"),
		"deskripsi":           value(c, "deskripsi"),
	}
	method, path := http.MethodPost, "/master/jenis-kegiatan/"
	if id := value(c, "id"); id != "" {
		method, path = http.MethodPut, path+id
	}
	return master_models.RedirectWithMessage(c, "/jenis-kegiatan", master_models.Submit(c, method, path, body))
}

func DeleteJenis(c *fiber.Ctx) error {
	path := "/master/jenis-kegiatan/" + c.Params("id")
	return master_models.RedirectWithMessage(c, "/jenis-kegiatan", master_models.Submit(c, http.MethodDelete, path, nil))
}

func IndexRuang(c *fiber.Ctx) error {
	data, err := master_models.List[types.Ruang](c, "/master/ruang/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	prodi, err := master_models.List[types.Prodi](c, "/master/program-studi/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	return render(c, "modules/ruang/views/index", "Ruang", fiber.Map{
		"Rows":  data,
		"Prodi": prodi,
	})
}

func SaveRuang(c *fiber.Ctx) error {
	fasilitas := strings.TrimSpace(c.FormValue("fasilitas"))
	lantai, err := optionalInt(c.FormValue("lantai"))
	if err != nil {
		return master_models.RedirectWithMessage(c, "/ruang", err)
	}
	kapasitas, err := optionalInt(c.FormValue("kapasitas"))
	if err != nil {
		return master_models.RedirectWithMessage(c, "/ruang", err)
	}
	var raw json.RawMessage
	if fasilitas != "" {
		raw = json.RawMessage(fasilitas)
	}
	body := map[string]interface{}{
		"nama_ruang":   value(c, "nama_ruang"),
		"kode_ruang":   value(c, "kode_ruang"),
		"gedung":       value(c, "gedung"),
		"lantai":       lantai,
		"kapasitas":    kapasitas,
		"fasilitas":    raw,
		"deskripsi":    value(c, "deskripsi"),
		"status_ruang": value(c, "status_ruang"),
		"id_prodi":     value(c, "id_prodi"),
	}
	method, path := http.MethodPost, "/master/ruang/"
	if id := value(c, "id"); id != "" {
		method, path = http.MethodPut, path+id
	}
	return master_models.RedirectWithMessage(c, "/ruang", master_models.Submit(c, method, path, body))
}

func DeleteRuang(c *fiber.Ctx) error {
	path := "/master/ruang/" + c.Params("id")
	return master_models.RedirectWithMessage(c, "/ruang", master_models.Submit(c, http.MethodDelete, path, nil))
}

func render(c *fiber.Ctx, view, title string, data fiber.Map) error {
	user, _ := c.Locals("CurrentUser").(types.User)
	data["Title"] = title
	data["CurrentUser"] = user
	data["Error"] = c.Query("error")
	data["Success"] = c.Query("success")
	return c.Render(view, data, c.Locals("Main").(string))
}

func value(c *fiber.Ctx, key string) string {
	return strings.TrimSpace(c.FormValue(key))
}

func optionalInt(value string) (*int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return nil, errors.New("kolom angka tidak valid")
	}
	if parsed < 0 {
		return nil, errors.New("nilai angka tidak boleh negatif")
	}
	return &parsed, nil
}
