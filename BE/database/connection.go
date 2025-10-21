package database

import (
    "fmt"
    "log"
    "gorm.io/driver/postgres"
	 "github.com/joho/godotenv"
    "gorm.io/gorm"
    "os"
)

var DB *gorm.DB

func ConnectDB() {
	err := godotenv.Load()
		if err != nil {
			log.Fatal("❌ Error loading .env file")
    }
	 // 🔹 Ambil environment variable
    dbHost := os.Getenv("HOST")
    dbPort := os.Getenv("PORT")
    dbUser := os.Getenv("USER")
    dbPass := os.Getenv("PASS")
    dbName := os.Getenv("DB_NAME")
    // dbTimezone := os.Getenv("DB_TIMEZONE")
    dsn := fmt.Sprintf(
        "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
        dbHost, dbUser, dbPass, dbName, dbPort,
    )
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatal("❌ Gagal konek ke database:", err)
    }

    fmt.Println("✅ PostgreSQL connected")
    DB = db
}
