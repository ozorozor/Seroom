package main

import (
	"log"
	"os"
	"time"

	"starter-service/database"
	middleware "starter-service/middlewares"
	"starter-service/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	database.Connect()
	bootstrapAdmin()
	startCompletionJob()

	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = "3013"
	}

	origins := os.Getenv("CORS_ALLOW_ORIGINS")
	if origins == "" {
		origins = "http://localhost:5010"
	}

	app := fiber.New(fiber.Config{
		ReadBufferSize: 16384, // query string datatable yang panjang tidak memicu HTTP 431
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH",
		AllowHeaders: "Content-Type,Authorization",
		AllowOrigins: origins,
	}))

	routes.SetupRoutes(app)

	log.Println("🚀 service berjalan di port", httpPort)
	log.Fatal(app.Listen(":" + httpPort))
}

func bootstrapAdmin() {
	var count int64
	if err := database.DB.Raw(`SELECT COUNT(*) FROM users WHERE status_data = TRUE`).Scan(&count).Error; err != nil {
		log.Println("bootstrap admin: gagal memeriksa user; pastikan schema sudah dijalankan:", err)
		return
	}
	if count > 0 {
		return
	}

	username := os.Getenv("ADMIN_USERNAME")
	password := os.Getenv("ADMIN_PASSWORD")
	if username == "" || password == "" {
		log.Println("bootstrap admin: belum ada user; set ADMIN_USERNAME dan ADMIN_PASSWORD untuk membuat admin pertama")
		return
	}
	if len(password) < 8 || len(password) > 72 {
		log.Println("bootstrap admin: ADMIN_PASSWORD harus 8 sampai 72 byte")
		return
	}
	hash, err := middleware.HashPassword(password)
	if err != nil {
		log.Println("bootstrap admin: gagal mengamankan password:", err)
		return
	}
	if err := database.DB.Exec(`INSERT INTO users (username, password, nama_lengkap, role)
		VALUES (?, ?, ?, 'Admin')`, username, hash, username).Error; err != nil {
		log.Println("bootstrap admin: gagal membuat admin pertama:", err)
		return
	}
	log.Println("bootstrap admin: akun administrator pertama berhasil dibuat")
}

func startCompletionJob() {
	ticker := time.NewTicker(time.Minute)
	go func() {
		for range ticker.C {
			err := database.DB.Exec(`UPDATE jadwal_kegiatan
				SET status_jadwal = 'Selesai'
				WHERE status_jadwal = 'Disetujui'
				  AND status_data = TRUE
				  AND waktu_selesai <= CURRENT_TIMESTAMP`).Error
			if err != nil {
				log.Println("job selesai:", err)
			}
		}
	}()
}
