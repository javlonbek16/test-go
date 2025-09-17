package database

import (
    "log"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

func Connect(dbURL string) *gorm.DB {
    db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
    if err != nil {
        log.Fatal("❌ DB ga ulanishda xatolik:", err)
    }

    log.Println("✅ Database ulandi")
    return db
}
