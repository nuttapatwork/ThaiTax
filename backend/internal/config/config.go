package config

import (
	"os"
	"github.com/joho/godotenv"
	"log"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	OCRProvider     string // "google_vision" | "tesseract" | "mock"
	GoogleVisionKey string
	UploadDir       string
	AllowedOrigins  string
	Environment     string // "development" | "production"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load reads configuration from environment variables, applying sane
// development defaults so the server can boot locally without a .env file.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		// ถ้าไม่เจอไฟล์ .env ก็แค่แจ้งเตือน แต่ไม่ถึงกับพัง (เผื่อรันบน Production ที่ใช้ Env จริงๆ)
		log.Println("Warning: No .env file found or error loading it. Using system environment variables or defaults.")
	}
	return &Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "host=localhost user=postgres password=1234 dbname=thaitax port=5432 sslmode=disable"),
		JWTSecret:       getEnv("JWT_SECRET", "dev-secret-change-me-in-production"),
		OCRProvider:     getEnv("OCR_PROVIDER", "mock"),
		GoogleVisionKey: getEnv("GOOGLE_VISION_API_KEY", ""),
		UploadDir:       getEnv("UPLOAD_DIR", "./uploads"),
		AllowedOrigins:  getEnv("ALLOWED_ORIGINS", "http://localhost:5173"),
		Environment:     getEnv("ENVIRONMENT", "development"),
	}
}
