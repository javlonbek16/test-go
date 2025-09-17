package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	// .env faylini yuklaymiz
	err := godotenv.Load()
	if err != nil {
		log.Println(".env fayl topilmadi, tizim o'zgaruvchilaridan foydalaniladi")
	}
}

// GetEnv - environment variable o'qish
func GetEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}
