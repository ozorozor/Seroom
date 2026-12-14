package main

import (
	"log"
	"os"

	"starter-frontend/helpers"
	"starter-frontend/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load("app/.env"); err != nil {
		log.Println("⚠️  app/.env tidak ditemukan, lanjut pakai environment sistem")
	}
}

func main() {
	// Template engine: semua view dicari dari root project, ekstensi .html
	engine := html.New("./", ".html")
	engine.AddFunc("inc", helpers.Inc)
	engine.AddFunc("formatDateTime", helpers.FormatDateTime)

	app := fiber.New(fiber.Config{
		Views: engine,
	})

	// Panic di satu handler tidak mematikan seluruh server (balas HTTP 500)
	app.Use(recover.New())

	routes.SetupRoutes(app)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "5010"
	}
	log.Println("🚀 frontend berjalan di http://localhost:" + port)
	log.Fatal(app.Listen(":" + port))
}
