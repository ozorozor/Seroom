package jadwal_controllers

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	jadwal_models "starter-frontend/modules/jadwal/models"
	master_models "starter-frontend/modules/master/models"
	"starter-frontend/types"

	"github.com/gofiber/fiber/v2"
)

func Index(c *fiber.Ctx) error {
	data, err := jadwal_models.List[types.Schedule](c, "/jadwal/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	user := c.Locals("CurrentUser").(types.User)
	return c.Render("modules/jadwal/views/index", fiber.Map{
		"Title":       "Jadwal",
		"CurrentUser": user,
		"Rows":        data,
		"Error":       c.Query("error"),
		"Success":     c.Query("success"),
	}, c.Locals("Main").(string))
}

func BookingPage(c *fiber.Ctx) error {
	rooms, err := master_models.List[types.Ruang](c, "/master/ruang/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	kinds, err := master_models.List[types.JenisKegiatan](c, "/master/jenis-kegiatan/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	prodi, err := master_models.List[types.Prodi](c, "/master/program-studi/")
	if err != nil {
		return c.Status(fiber.StatusBadGateway).SendString(err.Error())
	}
	user := c.Locals("CurrentUser").(types.User)
	return c.Render("modules/jadwal/views/booking", fiber.Map{
		"Title":       "Booking Ruang",
		"CurrentUser": user,
		"Rooms":       rooms,
		"Kinds":       kinds,
		"Prodi":       prodi,
		"Error":       c.Query("error"),
	}, c.Locals("Main").(string))
}

func Book(c *fiber.Ctx) error {
	user := c.Locals("CurrentUser").(types.User)
	body := map[string]interface{}{
		"id_ruang":          strings.TrimSpace(c.FormValue("id_ruang")),
		"id_jenis_kegiatan": strings.TrimSpace(c.FormValue("id_jenis_kegiatan")),
		"nama_kegiatan":     strings.TrimSpace(c.FormValue("nama_kegiatan")),
		"jumlah_peserta":    optionalInt(c.FormValue("jumlah_peserta")),
		"deskripsi":         strings.TrimSpace(c.FormValue("deskripsi")),
		"peminjam":          strings.TrimSpace(c.FormValue("peminjam")),
		"no_hp_peminjam":    strings.TrimSpace(c.FormValue("no_hp_peminjam")),
		"jenis_peminjam":    strings.TrimSpace(c.FormValue("jenis_peminjam")),
		"id_prodi":          strings.TrimSpace(c.FormValue("id_prodi")),
		"waktu_mulai":       strings.TrimSpace(c.FormValue("waktu_mulai")),
		"waktu_selesai":     strings.TrimSpace(c.FormValue("waktu_selesai")),
	}
	if count := strings.TrimSpace(c.FormValue("jumlah_peserta")); count != "" {
		parsed, err := strconv.Atoi(count)
		if err != nil || parsed < 0 {
			return c.Redirect("/jadwal/booking?error=Jumlah+peserta+tidak+valid")
		}
		body["jumlah_peserta"] = parsed
	}
	err := jadwal_models.Submit(c, http.MethodPost, "/jadwal/", body)
	if err != nil {
		return c.Redirect("/jadwal/booking?error=" + url.QueryEscape(err.Error()))
	}
	if user.Role == "Admin" || user.Role == "Dosen" || user.Role == "Mahasiswa" {
		return c.Redirect("/jadwal?success=Booking+berhasil+disetujui")
	}
	return c.Redirect("/jadwal")
}

func Cancel(c *fiber.Ctx) error {
	body := map[string]string{"alasan_pembatalan": strings.TrimSpace(c.FormValue("alasan_pembatalan"))}
	path := "/jadwal/" + c.Params("id") + "/batal"
	err := jadwal_models.Submit(c, http.MethodPost, path, body)
	if err != nil {
		return c.Redirect("/jadwal?error=" + url.QueryEscape(err.Error()))
	}
	return c.Redirect("/jadwal?success=Jadwal+berhasil+dibatalkan")
}

func optionalInt(value string) *int {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	result, err := strconv.Atoi(value)
	if err != nil || result < 0 {
		return nil
	}
	return &result
}
