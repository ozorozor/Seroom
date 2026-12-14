package jadwal_controllers

import (
	"errors"
	"log"
	"strings"
	"time"

	"starter-service/database"
	auth_models "starter-service/modules/auth/models"
	jadwal_models "starter-service/modules/jadwal/models"
	"starter-service/types"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var jakarta = time.FixedZone("Asia/Jakarta", 7*60*60)

func List(c *fiber.Ctx) error {
	var data []jadwal_models.Jadwal
	err := database.DB.Raw(`SELECT j.id_jadwal_kegiatan::text AS id_jadwal_kegiatan,
		j.id_ruang::text AS id_ruang, r.nama_ruang, j.id_jenis_kegiatan::text AS id_jenis_kegiatan,
		jen.nama_jenis_kegiatan, j.nama_kegiatan, j.jumlah_peserta,
		COALESCE(j.deskripsi, '') AS deskripsi, j.peminjam, COALESCE(j.no_hp_peminjam, '') AS no_hp_peminjam,
		j.jenis_peminjam::text AS jenis_peminjam, COALESCE(j.id_prodi::text, '') AS id_prodi,
		COALESCE(j.id_user_peminjam::text, '') AS id_user_peminjam,
		to_char(j.waktu_mulai, 'YYYY-MM-DD"T"HH24:MI:SS') AS waktu_mulai,
		to_char(j.waktu_selesai, 'YYYY-MM-DD"T"HH24:MI:SS') AS waktu_selesai,
		j.status_jadwal::text AS status_jadwal, COALESCE(j.alasan_pembatalan, '') AS alasan_pembatalan
		FROM jadwal_kegiatan j
		JOIN ruang r ON r.id_ruang = j.id_ruang
		JOIN jenis_kegiatan jen ON jen.id_jenis_kegiatan = j.id_jenis_kegiatan
		WHERE j.status_data = TRUE
		ORDER BY j.waktu_mulai DESC`).Scan(&data).Error
	if err != nil {
		log.Printf("list schedules failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal mengambil jadwal", nil)
	}
	return respond(c, fiber.StatusOK, true, "Success", data)
}

func Book(c *fiber.Ctx) error {
	user := c.Locals("authUser").(auth_models.User)
	if user.Role != "Dosen" && user.Role != "Mahasiswa" && user.Role != "Admin" {
		return respond(c, fiber.StatusForbidden, false, "Role ini tidak dapat memesan ruang", nil)
	}

	var form jadwal_models.BookingForm
	if err := c.BodyParser(&form); err != nil {
		return respond(c, fiber.StatusBadRequest, false, "Data booking tidak valid", nil)
	}
	form.NamaKegiatan = strings.TrimSpace(form.NamaKegiatan)
	if !validUUID(form.IDRuang) || !validUUID(form.IDJenisKegiatan) ||
		form.NamaKegiatan == "" || len(form.NamaKegiatan) > 150 {
		return respond(c, fiber.StatusBadRequest, false, "Ruang, jenis kegiatan, dan nama kegiatan wajib diisi dengan benar", nil)
	}
	if form.JumlahPeserta != nil && *form.JumlahPeserta < 0 {
		return respond(c, fiber.StatusBadRequest, false, "Jumlah peserta tidak boleh negatif", nil)
	}
	if form.IDProdi != "" && !validUUID(form.IDProdi) {
		return respond(c, fiber.StatusBadRequest, false, "ID program studi tidak valid", nil)
	}
	if form.IDProdi != "" {
		var active bool
		err := database.DB.Raw(`SELECT EXISTS (SELECT 1 FROM master_program_studi
			WHERE id_prodi = ? AND status_data = TRUE)`, form.IDProdi).Scan(&active).Error
		if err != nil {
			log.Printf("check program study status failed: %v", err)
			return respond(c, fiber.StatusInternalServerError, false, "Gagal memeriksa program studi", nil)
		}
		if !active {
			return respond(c, fiber.StatusNotFound, false, "Program studi tidak ditemukan", nil)
		}
	}
	start, err := parseJakartaTime(form.WaktuMulai)
	if err != nil {
		return respond(c, fiber.StatusBadRequest, false, "Format waktu mulai tidak valid", nil)
	}
	end, err := parseJakartaTime(form.WaktuSelesai)
	if err != nil || !end.After(start) {
		return respond(c, fiber.StatusBadRequest, false, "Waktu selesai harus setelah waktu mulai", nil)
	}
	if !start.After(time.Now().In(jakarta)) {
		return respond(c, fiber.StatusBadRequest, false, "Waktu mulai harus di masa mendatang", nil)
	}

	var roomStatus string
	roomResult := database.DB.Raw(`SELECT status_ruang::text FROM ruang
		WHERE id_ruang = ? AND status_data = TRUE`, form.IDRuang).Scan(&roomStatus)
	if roomResult.Error != nil {
		log.Printf("check room status failed: %v", roomResult.Error)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal memeriksa status ruang", nil)
	}
	if roomStatus == "" {
		return respond(c, fiber.StatusNotFound, false, "Ruang tidak ditemukan", nil)
	}
	if roomStatus != "Aktif" {
		return respond(c, fiber.StatusConflict, false, "Ruang tidak aktif dan tidak dapat dibooking", nil)
	}
	var activeKind bool
	if err := database.DB.Raw(`SELECT EXISTS (SELECT 1 FROM jenis_kegiatan
		WHERE id_jenis_kegiatan = ? AND status_data = TRUE)`, form.IDJenisKegiatan).Scan(&activeKind).Error; err != nil {
		log.Printf("check activity type failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal memeriksa jenis kegiatan", nil)
	}
	if !activeKind {
		return respond(c, fiber.StatusNotFound, false, "Jenis kegiatan tidak ditemukan", nil)
	}

	peminjam := strings.TrimSpace(form.Peminjam)
	noHP := strings.TrimSpace(form.NoHPPeminjam)
	jenis := strings.TrimSpace(form.JenisPeminjam)
	idUser := interface{}(nil)
	if user.Role == "Admin" {
		if jenis != "Unit Kerja" && jenis != "Eksternal" {
			return respond(c, fiber.StatusBadRequest, false, "Admin hanya dapat booking atas nama Unit Kerja atau Eksternal", nil)
		}
		if peminjam == "" || len(peminjam) > 100 || len(noHP) > 20 {
			return respond(c, fiber.StatusBadRequest, false, "Nama atau nomor HP peminjam tidak valid", nil)
		}
	} else {
		jenis = user.Role
		peminjam = user.NamaLengkap
		noHP = user.NoHP
		idUser = user.ID
	}
	if len(peminjam) > 100 || len(noHP) > 20 {
		return respond(c, fiber.StatusBadRequest, false, "Nama peminjam atau nomor HP terlalu panjang", nil)
	}

	result := database.DB.Exec(`INSERT INTO jadwal_kegiatan
		(id_ruang, id_jenis_kegiatan, nama_kegiatan, jumlah_peserta, deskripsi, peminjam,
		 no_hp_peminjam, jenis_peminjam, id_user_peminjam, id_prodi, waktu_mulai, waktu_selesai, created_by)
		VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''), ?::jenis_peminjam_enum,
		 ?, NULLIF(?, '')::uuid, ?, ?, ?)`,
		form.IDRuang, form.IDJenisKegiatan, form.NamaKegiatan, form.JumlahPeserta,
		strings.TrimSpace(form.Deskripsi), peminjam, noHP, jenis, idUser,
		form.IDProdi, start.Format("2006-01-02 15:04:05"), end.Format("2006-01-02 15:04:05"), user.ID)
	if result.Error != nil {
		if strings.Contains(result.Error.Error(), "Ruangan sudah terjadwal pada rentang waktu tersebut") {
			return respond(c, fiber.StatusConflict, false, "Ruangan sudah terjadwal pada rentang waktu tersebut", nil)
		}
		code := database.ErrorCode(result.Error)
		if code == "23503" || code == "23514" || code == "22P02" {
			return respond(c, fiber.StatusBadRequest, false, "Booking gagal. Periksa kembali data ruang, jenis kegiatan, dan waktu", nil)
		}
		log.Printf("create booking failed: %v", result.Error)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal menyimpan booking", nil)
	}
	return respond(c, fiber.StatusCreated, true, "Booking berhasil disetujui", nil)
}

func Cancel(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return respond(c, fiber.StatusBadRequest, false, "ID jadwal tidak valid", nil)
	}
	var form jadwal_models.CancelForm
	if err := c.BodyParser(&form); err != nil {
		return respond(c, fiber.StatusBadRequest, false, "Alasan pembatalan wajib diisi", nil)
	}
	form.Alasan = strings.TrimSpace(form.Alasan)
	if form.Alasan == "" {
		return respond(c, fiber.StatusBadRequest, false, "Alasan pembatalan wajib diisi", nil)
	}
	user := c.Locals("authUser").(auth_models.User)
	var result *gorm.DB
	switch user.Role {
	case "Admin", "Staff":
		result = database.DB.Exec(`UPDATE jadwal_kegiatan
			SET status_jadwal = 'Dibatalkan', alasan_pembatalan = ?, dibatalkan_oleh = ?
			WHERE id_jadwal_kegiatan = ? AND status_data = TRUE AND status_jadwal = 'Disetujui'
			  AND waktu_selesai > CURRENT_TIMESTAMP`, form.Alasan, user.ID, id.String())
	case "Dosen", "Mahasiswa":
		result = database.DB.Exec(`UPDATE jadwal_kegiatan
			SET status_jadwal = 'Dibatalkan', alasan_pembatalan = ?, dibatalkan_oleh = ?
			WHERE id_jadwal_kegiatan = ? AND status_data = TRUE AND status_jadwal = 'Disetujui'
			  AND id_user_peminjam = ? AND waktu_mulai > CURRENT_TIMESTAMP`,
			form.Alasan, user.ID, id.String(), user.ID)
	default:
		return respond(c, fiber.StatusForbidden, false, "Role ini tidak dapat membatalkan jadwal", nil)
	}
	if result.Error != nil {
		log.Printf("cancel schedule failed: %v", result.Error)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal membatalkan jadwal", nil)
	}
	if result.RowsAffected == 0 {
		return respond(c, fiber.StatusConflict, false, "Jadwal tidak dapat dibatalkan: periksa hak akses, status, dan waktu kegiatan", nil)
	}
	return respond(c, fiber.StatusOK, true, "Jadwal berhasil dibatalkan", nil)
}

func Today(c *fiber.Ctx) error {
	var data []jadwal_models.Jadwal
	err := database.DB.Raw(`SELECT id_jadwal_kegiatan::text AS id_jadwal_kegiatan,
		id_ruang::text AS id_ruang, nama_ruang, nama_kegiatan,
		nama_jenis_kegiatan, peminjam, to_char(waktu_mulai, 'HH24:MI') AS waktu_mulai,
		to_char(waktu_selesai, 'HH24:MI') AS waktu_selesai
		FROM v_ruangan_terpakai_hari_ini ORDER BY nama_ruang, waktu_mulai`).Scan(&data).Error
	if err != nil {
		log.Printf("today schedule query failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal mengambil jadwal hari ini", nil)
	}
	return respond(c, fiber.StatusOK, true, "Success", data)
}

func Live(c *fiber.Ctx) error {
	var data []jadwal_models.DashboardRoom
	err := database.DB.Raw(`SELECT r.id_ruang::text AS id_ruang, r.nama_ruang,
		COALESCE(r.gedung, '') AS gedung, r.lantai,
		COALESCE(j.nama_kegiatan, '') AS nama_kegiatan,
		COALESCE(jen.nama_jenis_kegiatan, '') AS nama_jenis_kegiatan,
		COALESCE(j.peminjam, '') AS peminjam,
		COALESCE(to_char(j.waktu_mulai, 'YYYY-MM-DD"T"HH24:MI:SS'), '') AS waktu_mulai,
		COALESCE(to_char(j.waktu_selesai, 'YYYY-MM-DD"T"HH24:MI:SS'), '') AS waktu_selesai,
		CASE WHEN j.id_jadwal_kegiatan IS NOT NULL THEN 'Terpakai' ELSE 'Kosong' END AS status_sekarang
		FROM ruang r
		LEFT JOIN jadwal_kegiatan j ON j.id_ruang = r.id_ruang
			AND j.status_jadwal = 'Disetujui' AND j.status_data = TRUE
			AND j.waktu_mulai <= CURRENT_TIMESTAMP AND CURRENT_TIMESTAMP < j.waktu_selesai
		LEFT JOIN jenis_kegiatan jen ON jen.id_jenis_kegiatan = j.id_jenis_kegiatan
		WHERE r.status_ruang = 'Aktif' AND r.status_data = TRUE
		ORDER BY r.nama_ruang`).Scan(&data).Error
	if err != nil {
		log.Printf("live room query failed: %v", err)
		return respond(c, fiber.StatusInternalServerError, false, "Gagal mengambil status live ruang", nil)
	}
	return respond(c, fiber.StatusOK, true, "Success", data)
}

func parseJakartaTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05", "2006-01-02T15:04"} {
		var parsed time.Time
		var err error
		if layout == time.RFC3339Nano {
			parsed, err = time.Parse(layout, value)
			if err == nil {
				return parsed.In(jakarta), nil
			}
		} else {
			parsed, err = time.ParseInLocation(layout, value, jakarta)
			if err == nil {
				return parsed, nil
			}
		}
	}
	return time.Time{}, errors.New("invalid datetime")
}

func validUUID(value string) bool {
	_, err := uuid.Parse(value)
	return err == nil
}

func respond(c *fiber.Ctx, status int, success bool, message string, data interface{}) error {
	return c.Status(status).JSON(types.Response[any]{
		Success: success,
		Message: message,
		Data:    data,
	})
}
