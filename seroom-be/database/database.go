package database

import (
	"fmt"
	"log"
	"time"

	"starter-service/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DB — koneksi database utama (PostgreSQL).
// Tidak ada migrasi otomatis: perubahan struktur ditulis di database/schema.sql
// dan dijalankan manual.
var DB *gorm.DB

func Connect() {
	cfg := config.LoadConfig()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
		cfg.DBHost, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBPort, cfg.SSLMode)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek ke database: ", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Gagal mengambil *sql.DB: ", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	var databaseName string
	if err := DB.Raw("SELECT current_database()").Scan(&databaseName).Error; err != nil {
		log.Fatal("Gagal memeriksa database aktif: ", err)
	}
	log.Println("Koneksi database berhasil:", databaseName)
}
