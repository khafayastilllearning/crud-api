package database

import (
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"os"
)

var DB *gorm.DB

func Connect() {

	dsn := os.Getenv("DATABASE_URL")

	if dsn == "" {
		log.Println("DATABASE_URL not set, using local database")

		dsn = "host=localhost user=postgres password=1234 dbname=orders port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatal("Database connection failed:", err)
	}

	DB = db
}