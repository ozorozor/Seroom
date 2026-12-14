package master_controllers

import (
	"encoding/json"
	"log"
	"strings"

	"starter-service/database"
	auth_models "starter-service/modules/auth/models"
	master_models "starter-service/modules/master/models"
	"starter-service/types"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func ListProdi(c *fiber.Ctx) error {
	var data []master_models.Prodi
	err := database.DB.Raw(`SELECT id_prodi::text AS id_prodi, kode_prodi, nama_program_studi
		FROM master_program_studi WHERE status_data = TRUE ORDER BY nama_program_studi`).Scan(&data).Error
	if err != nil {
		return databaseFailure(c, err, "", "Gagal mengambil program studi")
	}
	return success(c, fiber.StatusOK, "Success", data)
}

func CreateProdi(c *fiber.Ctx) error {
	var form master_models.ProdiForm
	if err := c.BodyParser(&form); err != nil {
		return fail(c, fiber.StatusBadRequest, "Data program studi tidak valid")
	}
	form.Kode, form.Nama = strings.TrimSpace(form.Kode), strings.TrimSpace(form.Nama)
	if form.Kode == "" || form.Nama == "" || len(form.Kode) > 20 || len(form.Nama) > 150 {
		return fail(c, fiber.StatusBadRequest, "Kode dan nama program studi wajib diisi")
	}
	var data master_models.Prodi
	err := database.DB.Raw(`INSERT INTO master_program_studi (kode_prodi, nama_program_studi)
		VALUES (?, ?) RETURNING id_prodi::text AS id_prodi, kode_prodi, nama_program_studi`,
		form.Kode, form.Nama).Scan(&data).Error
	if err != nil {
		return databaseFailure(c, err, "Kode program studi sudah digunakan", "Gagal membuat program studi")
	}
	return success(c, fiber.StatusCreated, "Program studi berhasil dibuat", data)
}

func UpdateProdi(c *fiber.Ctx) error {
	id, err := validID(c)
	if err != nil {
		return err
	}
	var form master_models.ProdiForm
	if err := c.BodyParser(&form); err != nil {
		return fail(c, fiber.StatusBadRequest, "Data program studi tidak valid")
	}
	form.Kode, form.Nama = strings.TrimSpace(form.Kode), strings.TrimSpace(form.Nama)
	if form.Kode == "" || form.Nama == "" || len(form.Kode) > 20 || len(form.Nama) > 150 {
		return fail(c, fiber.StatusBadRequest, "Kode dan nama program studi wajib diisi")
	}
	result := database.DB.Exec(`UPDATE master_program_studi
		SET kode_prodi = ?, nama_program_studi = ?
		WHERE id_prodi = ? AND status_data = TRUE`, form.Kode, form.Nama, id)
	if result.Error != nil {
		return databaseFailure(c, result.Error, "Kode program studi sudah digunakan", "Gagal memperbarui program studi")
	}
	return updated(c, result.RowsAffected, "Program studi")
}

func DeleteProdi(c *fiber.Ctx) error {
	id, err := validID(c)
	if err != nil {
		return err
	}
	result := database.DB.Exec(`UPDATE master_program_studi SET status_data = FALSE
		WHERE id_prodi = ? AND status_data = TRUE`, id)
	if result.Error != nil {
		return databaseFailure(c, result.Error, "", "Gagal menonaktifkan program studi")
	}
	return updated(c, result.RowsAffected, "Program studi")
}

func ListJenisKegiatan(c *fiber.Ctx) error {
	var data []master_models.JenisKegiatan
	err := database.DB.Raw(`SELECT id_jenis_kegiatan::text AS id_jenis_kegiatan,
		nama_jenis_kegiatan, COALESCE(deskripsi, '') AS deskripsi
		FROM jenis_kegiatan WHERE status_data = TRUE ORDER BY nama_jenis_kegiatan`).Scan(&data).Error
	if err != nil {
		return databaseFailure(c, err, "", "Gagal mengambil jenis kegiatan")
	}
	return success(c, fiber.StatusOK, "Success", data)
}

func CreateJenisKegiatan(c *fiber.Ctx) error {
	var form master_models.JenisKegiatanForm
	if err := c.BodyParser(&form); err != nil {
		return fail(c, fiber.StatusBadRequest, "Data jenis kegiatan tidak valid")
	}
	form.Nama = strings.TrimSpace(form.Nama)
	if form.Nama == "" || len(form.Nama) > 100 {
		return fail(c, fiber.StatusBadRequest, "Nama jenis kegiatan wajib diisi")
	}
	user := c.Locals("authUser").(auth_models.User)
	var data master_models.JenisKegiatan
	err := database.DB.Raw(`INSERT INTO jenis_kegiatan (nama_jenis_kegiatan, deskripsi, created_by)
		VALUES (?, NULLIF(?, ''), ?) RETURNING id_jenis_kegiatan::text AS id_jenis_kegiatan,
		nama_jenis_kegiatan, COALESCE(deskripsi, '') AS deskripsi`,
		form.Nama, strings.TrimSpace(form.Deskripsi), user.ID).Scan(&data).Error
	if err != nil {
		return databaseFailure(c, err, "", "Gagal membuat jenis kegiatan")
	}
	return success(c, fiber.StatusCreated, "Jenis kegiatan berhasil dibuat", data)
}

func UpdateJenisKegiatan(c *fiber.Ctx) error {
	id, err := validID(c)
	if err != nil {
		return err
	}
	var form master_models.JenisKegiatanForm
	if err := c.BodyParser(&form); err != nil {
		return fail(c, fiber.StatusBadRequest, "Data jenis kegiatan tidak valid")
	}
	form.Nama = strings.TrimSpace(form.Nama)
	if form.Nama == "" || len(form.Nama) > 100 {
		return fail(c, fiber.StatusBadRequest, "Nama jenis kegiatan wajib diisi")
	}
	result := database.DB.Exec(`UPDATE jenis_kegiatan SET nama_jenis_kegiatan = ?, deskripsi = NULLIF(?, '')
		WHERE id_jenis_kegiatan = ? AND status_data = TRUE`, form.Nama, strings.TrimSpace(form.Deskripsi), id)
	if result.Error != nil {
		return databaseFailure(c, result.Error, "", "Gagal memperbarui jenis kegiatan")
	}
	return updated(c, result.RowsAffected, "Jenis kegiatan")
}

func DeleteJenisKegiatan(c *fiber.Ctx) error {
	id, err := validID(c)
	if err != nil {
		return err
	}
	result := database.DB.Exec(`UPDATE jenis_kegiatan SET status_data = FALSE
		WHERE id_jenis_kegiatan = ? AND status_data = TRUE`, id)
	if result.Error != nil {
		return databaseFailure(c, result.Error, "", "Gagal menonaktifkan jenis kegiatan")
	}
	return updated(c, result.RowsAffected, "Jenis kegiatan")
}

func ListRuang(c *fiber.Ctx) error {
	var data []master_models.Ruang
	query := `SELECT id_ruang::text AS id_ruang, nama_ruang, kode_ruang,
		COALESCE(gedung, '') AS gedung, lantai, kapasitas, fasilitas, COALESCE(deskripsi, '') AS deskripsi,
		status_ruang::text AS status_ruang, COALESCE(id_prodi::text, '') AS id_prodi
		FROM ruang WHERE status_data = TRUE`
	user := c.Locals("authUser").(auth_models.User)
	if user.Role != "Admin" {
		query += ` AND status_ruang = 'Aktif'`
	}
	query += ` ORDER BY nama_ruang`
	err := database.DB.Raw(query).Scan(&data).Error
	if err != nil {
		return databaseFailure(c, err, "", "Gagal mengambil daftar ruang")
	}
	return success(c, fiber.StatusOK, "Success", data)
}

func CreateRuang(c *fiber.Ctx) error {
	form, err := parseRuang(c)
	if err != nil {
		return err
	}
	var data master_models.Ruang
	err = database.DB.Raw(`INSERT INTO ruang
		(nama_ruang, kode_ruang, gedung, lantai, kapasitas, fasilitas, deskripsi, status_ruang, id_prodi)
		VALUES (?, ?, NULLIF(?, ''), ?, ?, NULLIF(?, '')::jsonb, NULLIF(?, ''),
			?::status_ruang_enum, NULLIF(?, '')::uuid)
		RETURNING id_ruang::text AS id_ruang, nama_ruang, kode_ruang, COALESCE(gedung, '') AS gedung,
			lantai, kapasitas, fasilitas, COALESCE(deskripsi, '') AS deskripsi,
			status_ruang::text AS status_ruang, COALESCE(id_prodi::text, '') AS id_prodi`,
		form.Nama, form.Kode, form.Gedung, form.Lantai, form.Kapasitas,
		rawJSON(form.Fasilitas), form.Deskripsi, form.Status, form.IDProdi).Scan(&data).Error
	if err != nil {
		return databaseFailure(c, err, "Kode ruang sudah digunakan", "Gagal membuat ruang")
	}
	return success(c, fiber.StatusCreated, "Ruang berhasil dibuat", data)
}

func UpdateRuang(c *fiber.Ctx) error {
	id, err := validID(c)
	if err != nil {
		return err
	}
	form, err := parseRuang(c)
	if err != nil {
		return err
	}
	result := database.DB.Exec(`UPDATE ruang SET nama_ruang = ?, kode_ruang = ?,
		gedung = NULLIF(?, ''), lantai = ?, kapasitas = ?, fasilitas = NULLIF(?, '')::jsonb,
		deskripsi = NULLIF(?, ''), status_ruang = ?::status_ruang_enum, id_prodi = NULLIF(?, '')::uuid
		WHERE id_ruang = ? AND status_data = TRUE`,
		form.Nama, form.Kode, form.Gedung, form.Lantai, form.Kapasitas,
		rawJSON(form.Fasilitas), form.Deskripsi, form.Status, form.IDProdi, id)
	if result.Error != nil {
		return databaseFailure(c, result.Error, "Kode ruang sudah digunakan", "Gagal memperbarui ruang")
	}
	return updated(c, result.RowsAffected, "Ruang")
}

func DeleteRuang(c *fiber.Ctx) error {
	id, err := validID(c)
	if err != nil {
		return err
	}
	result := database.DB.Exec(`UPDATE ruang SET status_data = FALSE
		WHERE id_ruang = ? AND status_data = TRUE`, id)
	if result.Error != nil {
		return databaseFailure(c, result.Error, "", "Gagal menonaktifkan ruang")
	}
	return updated(c, result.RowsAffected, "Ruang")
}

func parseRuang(c *fiber.Ctx) (master_models.RuangForm, error) {
	var form master_models.RuangForm
	if err := c.BodyParser(&form); err != nil {
		return form, fail(c, fiber.StatusBadRequest, "Data ruang tidak valid")
	}
	form.Nama, form.Kode = strings.TrimSpace(form.Nama), strings.TrimSpace(form.Kode)
	form.Gedung, form.Deskripsi, form.IDProdi = strings.TrimSpace(form.Gedung), strings.TrimSpace(form.Deskripsi), strings.TrimSpace(form.IDProdi)
	form.Status = strings.TrimSpace(form.Status)
	if form.Status == "" {
		form.Status = "Aktif"
	}
	if form.Nama == "" || form.Kode == "" || len(form.Nama) > 100 || len(form.Kode) > 50 ||
		(form.Status != "Aktif" && form.Status != "Tidak Aktif" && form.Status != "Maintenance") {
		return form, fail(c, fiber.StatusBadRequest, "Nama, kode, atau status ruang tidak valid")
	}
	if (form.Lantai != nil && *form.Lantai < 0) || (form.Kapasitas != nil && *form.Kapasitas < 0) {
		return form, fail(c, fiber.StatusBadRequest, "Lantai dan kapasitas tidak boleh negatif")
	}
	if len(form.Fasilitas) > 0 && !json.Valid(form.Fasilitas) {
		return form, fail(c, fiber.StatusBadRequest, "Format fasilitas harus JSON yang valid")
	}
	if form.IDProdi != "" {
		if _, err := uuid.Parse(form.IDProdi); err != nil {
			return form, fail(c, fiber.StatusBadRequest, "ID program studi tidak valid")
		}
	}
	return form, nil
}

func validID(c *fiber.Ctx) (string, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return "", fail(c, fiber.StatusBadRequest, "ID tidak valid")
	}
	return id.String(), nil
}

func rawJSON(value json.RawMessage) string {
	if len(value) == 0 || string(value) == "null" {
		return ""
	}
	return string(value)
}

func updated(c *fiber.Ctx, rows int64, name string) error {
	if rows == 0 {
		return fail(c, fiber.StatusNotFound, name+" tidak ditemukan")
	}
	return success(c, fiber.StatusOK, name+" berhasil diperbarui", nil)
}

func success(c *fiber.Ctx, status int, message string, data interface{}) error {
	return c.Status(status).JSON(types.Response[any]{Success: true, Message: message, Data: data})
}

func fail(c *fiber.Ctx, status int, message string) error {
	return c.Status(status).JSON(types.Response[any]{Success: false, Message: message, Data: nil})
}

func databaseFailure(c *fiber.Ctx, err error, duplicateMessage, failureMessage string) error {
	if database.ErrorCode(err) == "23505" && duplicateMessage != "" {
		return fail(c, fiber.StatusConflict, duplicateMessage)
	}
	code := database.ErrorCode(err)
	if code == "23503" || code == "23514" {
		return fail(c, fiber.StatusBadRequest, "Referensi atau nilai data tidak valid")
	}
	log.Printf("master data query failed: %v", err)
	return fail(c, fiber.StatusInternalServerError, failureMessage)
}
