package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func init() {
	// Muat .env kalau ada (tidak wajib). Dicoba satu per satu.
	for _, path := range []string{"app/.env", ".env"} {
		if godotenv.Load(path) == nil {
			break
		}
	}
}

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	SSLMode    string
}

// LoadConfig — koneksi database utama aplikasi.
// TODO (magang): kalau butuh database kedua, buat fungsi LoadConfigXxx serupa.
func LoadConfig() Config {
	return Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     requireEnv("DB_USER"),
		DBPassword: requireEnv("DB_PASSWORD"),
		DBName:     requireEnv("DB_NAME"),
		SSLMode:    getEnv("SSL_MODE", "disable"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return defaultValue
}

// requireEnv menghentikan aplikasi kalau variabel penting belum diisi.
func requireEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		log.Fatalf("FATAL: variabel environment %s belum diisi (lihat app/.env.example)", key)
	}
	return value
}
