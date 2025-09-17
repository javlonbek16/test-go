package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                  string
	DBUrl                 string
	ClientID              string
	ClientUsername        string
	ClientPassword        string
	ClientIDIR            string
	ClientUsernameIR      string
	ClientPasswordIR      string
	AccessTokenURL        string
	JobURL                string
	RefreshTokenURL       string
	ProcessingResponseURL string
	ComparePhotoURL       string
	FileStorage           string
}

// LoadConfig .env faylini o‘qib, konfiguratsiyani qaytaradi
func LoadConfig() *Config {
	// .env faylini yuklash
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ .env topilmadi, OS environment variables ishlatiladi")
	}

	fs := getEnv("FILESYSTEM_DISK", "public")

	return &Config{
		Port:                  getEnv("APP_PORT", "8080"),
		DBUrl:                 getEnv("DB_URL", "postgres://user:pass@localhost:5432/mydb?sslmode=disable"),
		ClientID:              os.Getenv("MyID_CLIENT_ID"),
		ClientUsername:        os.Getenv("MyID_USERNAME"),
		ClientPassword:        os.Getenv("MyID_PASSWORD"),
		ClientIDIR:            os.Getenv("MyID_IR_CLIENT_ID"),
		ClientUsernameIR:      os.Getenv("MyID_IR_USERNAME"),
		ClientPasswordIR:      os.Getenv("MyID_IR_PASSWORD"),
		AccessTokenURL:        os.Getenv("MyID_ACCESS_TOKEN_URL"),
		JobURL:                os.Getenv("MyID_JOB_ID_URL"),
		RefreshTokenURL:       os.Getenv("MyID_REFRESH_TOKEN_URL"),
		ProcessingResponseURL: os.Getenv("MyID_PROCESSING_RESPONSE"),
		ComparePhotoURL:       os.Getenv("COMPARE_PHOTO_URL"),
		FileStorage:           fs,
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
